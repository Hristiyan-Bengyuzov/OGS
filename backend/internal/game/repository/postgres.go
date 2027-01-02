package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"ogs/internal/game"
	"ogs/internal/genre"
	"ogs/internal/platform/crud"
	"ogs/internal/review"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var _ game.Repository = (*Postgres)(nil)

const (
	sortByRating    = "rating"
	sortBySentiment = "sentiment"
)

const ratingTotals = `LEFT JOIN LATERAL (
SELECT coalesce(avg(rating), 0) AS average_rating, coalesce(avg(ai_sentiment_score), -1) AS average_sentiment
FROM reviews WHERE reviews.game_id = games.id AND reviews.status <> ?
) AS rating_totals ON true`

type Postgres struct {
	*crud.GormRepository[game.Game]
	db *gorm.DB
}

func NewPostgres(db *gorm.DB) *Postgres {
	return &Postgres{
		GormRepository: crud.NewGormRepository[game.Game](db, crud.GormConfig{
			Sortable: map[string]string{
				"id":            "id",
				"title":         "title",
				"price":         "price",
				sortByRating:    "average_rating",
				sortBySentiment: "average_sentiment",
				"releaseDate":   "release_date",
				"createdAt":     "created_at",
				"updatedAt":     "updated_at",
			},
			DefaultSort: "title",
			NotFound:    game.ErrNotFound,
		}),
		db: db,
	}
}

func (r *Postgres) List(ctx context.Context, opts crud.ListOptions) (crud.Page[game.Game], error) {
	return r.ListFiltered(ctx, game.Filter{}, opts)
}

func (r *Postgres) ListFiltered(ctx context.Context, filter game.Filter, opts crud.ListOptions) (crud.Page[game.Game], error) {
	page, err := r.GormRepository.ListFiltered(ctx, opts, func(tx *gorm.DB) *gorm.DB {
		if opts.OrderBy == sortByRating || opts.OrderBy == sortBySentiment {
			tx = tx.Joins(ratingTotals, review.StatusHidden)
		}
		if filter.Search != "" {
			tx = tx.Where("title ILIKE ?", contains(filter.Search))
		}
		if filter.PublisherID != nil {
			tx = tx.Where("publisher_id = ?", *filter.PublisherID)
		}
		if filter.GenreID != nil {
			tx = tx.Where("EXISTS (SELECT 1 FROM game_genres WHERE game_genres.game_id = games.id AND game_genres.genre_id = ?)", *filter.GenreID)
		}
		if filter.MinPrice != nil {
			tx = tx.Where("price >= ?", *filter.MinPrice)
		}
		if filter.MaxPrice != nil {
			tx = tx.Where("price <= ?", *filter.MaxPrice)
		}
		if filter.ReleasedFrom != nil {
			tx = tx.Where("release_date >= ?", *filter.ReleasedFrom)
		}
		if filter.ReleasedTo != nil {
			tx = tx.Where("release_date <= ?", *filter.ReleasedTo)
		}
		return tx
	})
	if err != nil {
		return crud.Page[game.Game]{}, err
	}
	if err := r.loadAssociations(ctx, page.Items); err != nil {
		return crud.Page[game.Game]{}, err
	}
	return page, nil
}

func (r *Postgres) GetByID(ctx context.Context, id uint) (*game.Game, error) {
	var g game.Game
	err := r.withAssociations(r.db.WithContext(ctx)).First(&g, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, game.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get game %d: %w", id, err)
	}
	ratings, err := r.ratings(ctx, []uint{id})
	if err != nil {
		return nil, err
	}
	g.Rating = ratings[id]
	return &g, nil
}

func (r *Postgres) Create(ctx context.Context, g *game.Game) error {
	if err := r.db.WithContext(ctx).Omit("Publisher", "Cover", "File", "Genres.*").Create(g).Error; err != nil {
		return fmt.Errorf("create game: %w", err)
	}
	return nil
}

func (r *Postgres) Update(ctx context.Context, g *game.Game) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(g).Select("*").Omit("id", "created_at", clause.Associations).Updates(g)
		if res.Error != nil {
			return fmt.Errorf("update game %d: %w", g.ID, res.Error)
		}
		if res.RowsAffected == 0 {
			return game.ErrNotFound
		}
		if err := tx.Model(g).Association("Genres").Replace(g.Genres); err != nil {
			return fmt.Errorf("replace genres of game %d: %w", g.ID, err)
		}
		return nil
	})
}

func (r *Postgres) FindGenres(ctx context.Context, ids []uint) ([]genre.Genre, error) {
	genres := []genre.Genre{}
	if len(ids) == 0 {
		return genres, nil
	}
	if err := r.db.WithContext(ctx).Where("id IN ?", ids).Order("name").Find(&genres).Error; err != nil {
		return nil, fmt.Errorf("find genres: %w", err)
	}
	return genres, nil
}

func (r *Postgres) loadAssociations(ctx context.Context, games []game.Game) error {
	if len(games) == 0 {
		return nil
	}
	ids := make([]uint, len(games))
	for i := range games {
		ids[i] = games[i].ID
	}
	var loaded []game.Game
	if err := r.withAssociations(r.db.WithContext(ctx)).Find(&loaded, ids).Error; err != nil {
		return fmt.Errorf("load game associations: %w", err)
	}
	ratings, err := r.ratings(ctx, ids)
	if err != nil {
		return err
	}
	byID := make(map[uint]*game.Game, len(loaded))
	for i := range loaded {
		byID[loaded[i].ID] = &loaded[i]
	}
	for i := range games {
		games[i].Rating = ratings[games[i].ID]
		if l, ok := byID[games[i].ID]; ok {
			games[i].Publisher = l.Publisher
			games[i].Genres = l.Genres
			games[i].Cover = l.Cover
			games[i].File = l.File
		}
	}
	return nil
}

func (r *Postgres) ratings(ctx context.Context, gameIDs []uint) (map[uint]game.Rating, error) {
	var totals []struct {
		GameID      uint
		Average     *float64
		Sentiment   *float64
		ReviewCount int64
	}
	err := r.db.WithContext(ctx).Model(&review.Review{}).
		Select("game_id, round(avg(rating), 2) AS average, round(avg(ai_sentiment_score), 2) AS sentiment, count(*) AS review_count").
		Where("game_id IN ? AND status <> ?", gameIDs, review.StatusHidden).Group("game_id").Scan(&totals).Error
	if err != nil {
		return nil, fmt.Errorf("load game ratings: %w", err)
	}
	ratings := make(map[uint]game.Rating, len(totals))
	for _, t := range totals {
		ratings[t.GameID] = game.Rating{Average: t.Average, Sentiment: t.Sentiment, ReviewCount: t.ReviewCount}
	}
	return ratings, nil
}

func (r *Postgres) withAssociations(tx *gorm.DB) *gorm.DB {
	return tx.Preload("Publisher").Preload("Cover").Preload("File").Preload("Genres", func(tx *gorm.DB) *gorm.DB {
		return tx.Order("genres.name")
	})
}

func (r *Postgres) SaveCover(ctx context.Context, cover *game.Cover) (string, error) {
	return saveObject(ctx, r.db, cover.GameID, cover)
}

func (r *Postgres) SaveFile(ctx context.Context, file *game.File) (string, error) {
	return saveObject(ctx, r.db, file.GameID, file)
}

func saveObject[T any](ctx context.Context, db *gorm.DB, gameID uint, row *T) (string, error) {
	var oldKey string
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var keys []string
		err := tx.Model(new(T)).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("game_id = ?", gameID).Pluck("object_key", &keys).Error
		if err != nil {
			return err
		}
		if len(keys) == 0 {
			return tx.Create(row).Error
		}
		oldKey = keys[0]
		err = tx.Model(new(T)).Where("game_id = ?", gameID).
			Select("*").Omit("id", "game_id", "created_at").Updates(row).Error
		if err != nil {
			return err
		}
		return tx.Where("game_id = ?", gameID).First(row).Error
	})
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return "", game.ErrConcurrentUpload
	}
	if err != nil {
		return "", fmt.Errorf("save %T of game %d: %w", *row, gameID, err)
	}
	return oldKey, nil
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func contains(s string) string {
	return "%" + likeEscaper.Replace(s) + "%"
}
