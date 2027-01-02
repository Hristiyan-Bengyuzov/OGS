package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ogs/internal/ai"
	"ogs/internal/game"
	"ogs/internal/library"
	"ogs/internal/platform/crud"
	"ogs/internal/review"
	"ogs/internal/user"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var _ review.Repository = (*Postgres)(nil)

type Postgres struct {
	*crud.GormRepository[review.Review]
	queue *crud.GormRepository[review.Review]
	db    *gorm.DB
}

func NewPostgres(db *gorm.DB) *Postgres {
	return &Postgres{
		GormRepository: crud.NewGormRepository[review.Review](db, crud.GormConfig{
			Sortable: map[string]string{
				"id":        "id",
				"rating":    "rating",
				"createdAt": "created_at",
				"updatedAt": "updated_at",
			},
			DefaultSort: "createdAt",
			NotFound:    review.ErrNotFound,
			Duplicate:   review.ErrAlreadyReviewed,
		}),
		queue: crud.NewGormRepository[review.Review](db, crud.GormConfig{
			Sortable: map[string]string{
				"id":               "id",
				"abuseProbability": "ai_abuse_probability",
				"createdAt":        "created_at",
				"updatedAt":        "updated_at",
			},
			DefaultSort: "createdAt",
			NotFound:    review.ErrNotFound,
		}),
		db: db,
	}
}

func (r *Postgres) ListVisible(ctx context.Context, gameID, viewerID uint, opts crud.ListOptions) (crud.Page[review.Review], error) {
	page, err := r.GormRepository.ListFiltered(ctx, opts, visible(gameID, viewerID))
	if err != nil {
		return crud.Page[review.Review]{}, err
	}
	if err := r.loadAuthors(ctx, page.Items); err != nil {
		return crud.Page[review.Review]{}, err
	}
	return page, nil
}

func (r *Postgres) Summarize(ctx context.Context, gameID, viewerID uint) (review.Summary, error) {
	var s review.Summary
	err := r.db.WithContext(ctx).Model(&review.Review{}).Scopes(visible(gameID, viewerID)).
		Select("round(avg(rating), 2) AS average_rating, round(avg(ai_sentiment_score), 2) AS average_sentiment").
		Scan(&s).Error
	if err != nil {
		return review.Summary{}, fmt.Errorf("summarize reviews of game %d: %w", gameID, err)
	}
	return s, nil
}

func (r *Postgres) GetByID(ctx context.Context, id uint) (*review.Review, error) {
	var rv review.Review
	err := r.db.WithContext(ctx).Preload("User").Preload("Game", unscoped).First(&rv, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, review.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get review %d: %w", id, err)
	}
	return &rv, nil
}

func (r *Postgres) GetByAuthor(ctx context.Context, userID, gameID uint) (*review.Review, error) {
	var rv review.Review
	err := r.db.WithContext(ctx).Preload("User").Where("user_id = ? AND game_id = ?", userID, gameID).First(&rv).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, review.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get review of game %d by user %d: %w", gameID, userID, err)
	}
	return &rv, nil
}

func (r *Postgres) OwnsGame(ctx context.Context, userID, gameID uint) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&library.LibraryEntry{}).
		Where("user_id = ? AND game_id = ? AND revoked_at IS NULL", userID, gameID).Count(&n).Error
	if err != nil {
		return false, fmt.Errorf("check that user %d owns game %d: %w", userID, gameID, err)
	}
	return n > 0, nil
}

func (r *Postgres) HasReviewed(ctx context.Context, userID, gameID uint) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&review.Review{}).
		Where("user_id = ? AND game_id = ?", userID, gameID).Count(&n).Error
	if err != nil {
		return false, fmt.Errorf("check that user %d reviewed game %d: %w", userID, gameID, err)
	}
	return n > 0, nil
}

func (r *Postgres) UpdateUnchanged(ctx context.Context, rv *review.Review, readAt time.Time) error {
	res := r.db.WithContext(ctx).Model(rv).Where("updated_at = ?", readAt).
		Select("*").Omit("id", "created_at", clause.Associations).Updates(rv)
	if res.Error != nil {
		return fmt.Errorf("update review %d: %w", rv.ID, res.Error)
	}
	if res.RowsAffected == 0 {
		return review.ErrChanged
	}
	return nil
}

func (r *Postgres) ListQueue(ctx context.Context, filter review.QueueFilter, opts crud.ListOptions) (crud.Page[review.Review], error) {
	page, err := r.queue.ListFiltered(ctx, opts, func(tx *gorm.DB) *gorm.DB {
		tx = tx.Where("status IN ?", []review.Status{review.StatusFlagged, review.StatusHidden})
		if filter.Status != "" {
			tx = tx.Where("status = ?", filter.Status)
		}
		if filter.DecisionSource != "" {
			tx = tx.Where("decision_source = ?", filter.DecisionSource)
		}
		return tx
	})
	if err != nil {
		return crud.Page[review.Review]{}, err
	}
	if err := r.loadAuthors(ctx, page.Items); err != nil {
		return crud.Page[review.Review]{}, err
	}
	if err := r.loadGames(ctx, page.Items); err != nil {
		return crud.Page[review.Review]{}, err
	}
	return page, nil
}

func (r *Postgres) Moderate(ctx context.Context, id uint, status review.Status, administratorID uint) error {
	now := time.Now()
	res := r.db.WithContext(ctx).Model(&review.Review{}).Where("id = ?", id).Updates(map[string]any{
		"status":          status,
		"decision_source": ai.SourceAdmin,
		"moderated_by_id": administratorID,
		"moderated_at":    now,
		"updated_at":      now,
	})
	if res.Error != nil {
		return fmt.Errorf("moderate review %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return review.ErrNotFound
	}
	return nil
}

func (r *Postgres) loadGames(ctx context.Context, reviews []review.Review) error {
	if len(reviews) == 0 {
		return nil
	}
	ids := make([]uint, len(reviews))
	for i := range reviews {
		ids[i] = reviews[i].GameID
	}
	var games []game.Game
	if err := r.db.WithContext(ctx).Unscoped().Find(&games, ids).Error; err != nil {
		return fmt.Errorf("load reviewed games: %w", err)
	}
	byID := make(map[uint]game.Game, len(games))
	for _, g := range games {
		byID[g.ID] = g
	}
	for i := range reviews {
		reviews[i].Game = byID[reviews[i].GameID]
	}
	return nil
}

func (r *Postgres) loadAuthors(ctx context.Context, reviews []review.Review) error {
	if len(reviews) == 0 {
		return nil
	}
	ids := make([]uint, len(reviews))
	for i := range reviews {
		ids[i] = reviews[i].UserID
	}
	var users []user.User
	if err := r.db.WithContext(ctx).Find(&users, ids).Error; err != nil {
		return fmt.Errorf("load review authors: %w", err)
	}
	byID := make(map[uint]user.User, len(users))
	for _, u := range users {
		byID[u.ID] = u
	}
	for i := range reviews {
		reviews[i].User = byID[reviews[i].UserID]
	}
	return nil
}

func visible(gameID, viewerID uint) func(*gorm.DB) *gorm.DB {
	return func(tx *gorm.DB) *gorm.DB {
		return tx.Where("game_id = ? AND (status <> ? OR user_id = ?)", gameID, review.StatusHidden, viewerID)
	}
}

func unscoped(tx *gorm.DB) *gorm.DB {
	return tx.Unscoped()
}
