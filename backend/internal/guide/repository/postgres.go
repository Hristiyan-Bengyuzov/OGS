package repository

import (
	"context"
	"errors"
	"fmt"

	"ogs/internal/guide"
	"ogs/internal/library"
	"ogs/internal/platform/crud"
	"ogs/internal/user"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var _ guide.Repository = (*Postgres)(nil)

const voteTotals = `LEFT JOIN LATERAL (
SELECT count(*) FILTER (WHERE helpful) - count(*) FILTER (WHERE NOT helpful) AS helpfulness
FROM guide_votes WHERE guide_votes.guide_id = guides.id
) AS vote_totals ON true`

type Postgres struct {
	list *crud.GormRepository[guide.Guide]
	db   *gorm.DB
}

func NewPostgres(db *gorm.DB) *Postgres {
	return &Postgres{
		list: crud.NewGormRepository[guide.Guide](db, crud.GormConfig{
			Sortable: map[string]string{
				"id":          "id",
				"title":       "title",
				"viewCount":   "view_count",
				"helpfulness": "helpfulness",
				"createdAt":   "created_at",
				"updatedAt":   "updated_at",
			},
			DefaultSort: "createdAt",
			NotFound:    guide.ErrNotFound,
		}),
		db: db,
	}
}

func (r *Postgres) ListByGame(ctx context.Context, gameID uint, category guide.Category, opts crud.ListOptions) (crud.Page[guide.Guide], error) {
	page, err := r.list.ListFiltered(ctx, opts, func(tx *gorm.DB) *gorm.DB {
		tx = tx.Joins(voteTotals).Where("guides.game_id = ?", gameID)
		if category != "" {
			tx = tx.Where("guides.category = ?", category)
		}
		return tx
	})
	if err != nil {
		return crud.Page[guide.Guide]{}, err
	}
	if err := r.loadAuthors(ctx, page.Items); err != nil {
		return crud.Page[guide.Guide]{}, err
	}
	return page, nil
}

func (r *Postgres) GetByID(ctx context.Context, id uint) (*guide.Guide, error) {
	return r.get(r.db.WithContext(ctx).Preload("Author"), id)
}

func (r *Postgres) GetDetails(ctx context.Context, id uint) (*guide.Guide, error) {
	return r.get(r.db.WithContext(ctx).Preload("Author").
		Preload("Sections", ordered).Preload("Sections.Images", ordered), id)
}

func (r *Postgres) AddView(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Model(&guide.Guide{}).Where("id = ?", id).
		UpdateColumn("view_count", gorm.Expr("view_count + 1"))
	if res.Error != nil {
		return fmt.Errorf("count a view of guide %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return guide.ErrNotFound
	}
	return nil
}

func (r *Postgres) Votes(ctx context.Context, guideIDs []uint, viewerID uint) (map[uint]guide.Votes, error) {
	votes := make(map[uint]guide.Votes, len(guideIDs))
	if len(guideIDs) == 0 {
		return votes, nil
	}
	var totals []struct {
		GuideID    uint
		Helpful    int64
		NotHelpful int64
	}
	err := r.db.WithContext(ctx).Model(&guide.Vote{}).
		Select("guide_id, count(*) FILTER (WHERE helpful) AS helpful, count(*) FILTER (WHERE NOT helpful) AS not_helpful").
		Where("guide_id IN ?", guideIDs).Group("guide_id").Scan(&totals).Error
	if err != nil {
		return nil, fmt.Errorf("count guide votes: %w", err)
	}
	for _, t := range totals {
		votes[t.GuideID] = guide.Votes{Helpful: t.Helpful, NotHelpful: t.NotHelpful}
	}
	if viewerID == 0 {
		return votes, nil
	}
	var mine []guide.Vote
	err = r.db.WithContext(ctx).Where("guide_id IN ? AND user_id = ?", guideIDs, viewerID).Find(&mine).Error
	if err != nil {
		return nil, fmt.Errorf("load votes of user %d: %w", viewerID, err)
	}
	for _, v := range mine {
		total := votes[v.GuideID]
		total.Mine = &v.Helpful
		votes[v.GuideID] = total
	}
	return votes, nil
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

func (r *Postgres) Create(ctx context.Context, g *guide.Guide) error {
	if err := r.db.WithContext(ctx).Omit(clause.Associations).Create(g).Error; err != nil {
		return fmt.Errorf("create guide: %w", err)
	}
	return nil
}

func (r *Postgres) Update(ctx context.Context, g *guide.Guide) error {
	res := r.db.WithContext(ctx).Model(g).Updates(map[string]any{"title": g.Title, "category": g.Category})
	if res.Error != nil {
		return fmt.Errorf("update guide %d: %w", g.ID, res.Error)
	}
	if res.RowsAffected == 0 {
		return guide.ErrNotFound
	}
	return nil
}

func (r *Postgres) Delete(ctx context.Context, id uint) ([]string, error) {
	var keys []string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var sectionIDs []uint
		err := tx.Model(&guide.Section{}).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("guide_id = ?", id).Pluck("id", &sectionIDs).Error
		if err != nil {
			return err
		}
		if keys, err = imageKeys(tx, sectionIDs); err != nil {
			return err
		}
		res := tx.Delete(&guide.Guide{}, id)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return guide.ErrNotFound
		}
		return nil
	})
	if errors.Is(err, guide.ErrNotFound) {
		return nil, err
	}
	if err != nil {
		return nil, fmt.Errorf("delete guide %d: %w", id, err)
	}
	return keys, nil
}

func (r *Postgres) GetSection(ctx context.Context, guideID, sectionID uint) (*guide.Section, error) {
	var s guide.Section
	err := r.db.WithContext(ctx).Preload("Images", ordered).
		Where("id = ? AND guide_id = ?", sectionID, guideID).First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, guide.ErrSectionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get section %d: %w", sectionID, err)
	}
	return &s, nil
}

func (r *Postgres) NextSectionPosition(ctx context.Context, guideID uint) (int, error) {
	return nextPosition(r.db.WithContext(ctx).Model(&guide.Section{}).Where("guide_id = ?", guideID))
}

func (r *Postgres) CreateSection(ctx context.Context, s *guide.Section) error {
	err := r.db.WithContext(ctx).Omit(clause.Associations).Create(s).Error
	if errors.Is(err, gorm.ErrForeignKeyViolated) {
		return guide.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("create section: %w", err)
	}
	return nil
}

func (r *Postgres) UpdateSection(ctx context.Context, s *guide.Section) error {
	res := r.db.WithContext(ctx).Model(s).Updates(map[string]any{
		"title":    s.Title,
		"body":     s.Body,
		"position": s.Position,
	})
	if res.Error != nil {
		return fmt.Errorf("update section %d: %w", s.ID, res.Error)
	}
	if res.RowsAffected == 0 {
		return guide.ErrSectionNotFound
	}
	return nil
}

func (r *Postgres) DeleteSection(ctx context.Context, id uint) ([]string, error) {
	var keys []string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var ids []uint
		err := tx.Model(&guide.Section{}).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", id).Pluck("id", &ids).Error
		if err != nil {
			return err
		}
		if len(ids) == 0 {
			return guide.ErrSectionNotFound
		}
		if keys, err = imageKeys(tx, ids); err != nil {
			return err
		}
		return tx.Delete(&guide.Section{}, id).Error
	})
	if errors.Is(err, guide.ErrSectionNotFound) {
		return nil, err
	}
	if err != nil {
		return nil, fmt.Errorf("delete section %d: %w", id, err)
	}
	return keys, nil
}

func (r *Postgres) GetImage(ctx context.Context, sectionID, imageID uint) (*guide.Image, error) {
	var img guide.Image
	err := r.db.WithContext(ctx).Where("id = ? AND section_id = ?", imageID, sectionID).First(&img).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, guide.ErrImageNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get image %d: %w", imageID, err)
	}
	return &img, nil
}

func (r *Postgres) NextImagePosition(ctx context.Context, sectionID uint) (int, error) {
	return nextPosition(r.db.WithContext(ctx).Model(&guide.Image{}).Where("section_id = ?", sectionID))
}

func (r *Postgres) CreateImage(ctx context.Context, img *guide.Image) error {
	err := r.db.WithContext(ctx).Create(img).Error
	if errors.Is(err, gorm.ErrForeignKeyViolated) {
		return guide.ErrSectionNotFound
	}
	if err != nil {
		return fmt.Errorf("create image: %w", err)
	}
	return nil
}

func (r *Postgres) MoveImage(ctx context.Context, img *guide.Image) error {
	res := r.db.WithContext(ctx).Model(img).Update("position", img.Position)
	if res.Error != nil {
		return fmt.Errorf("move image %d: %w", img.ID, res.Error)
	}
	if res.RowsAffected == 0 {
		return guide.ErrImageNotFound
	}
	return nil
}

func (r *Postgres) DeleteImage(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Delete(&guide.Image{}, id)
	if res.Error != nil {
		return fmt.Errorf("delete image %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return guide.ErrImageNotFound
	}
	return nil
}

func (r *Postgres) SaveVote(ctx context.Context, v *guide.Vote) error {
	err := r.db.WithContext(ctx).Omit(clause.Associations).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "guide_id"}, {Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"helpful", "updated_at"}),
	}).Create(v).Error
	if errors.Is(err, gorm.ErrForeignKeyViolated) {
		return guide.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("save vote on guide %d: %w", v.GuideID, err)
	}
	return nil
}

func (r *Postgres) DeleteVote(ctx context.Context, guideID, userID uint) error {
	res := r.db.WithContext(ctx).Where("guide_id = ? AND user_id = ?", guideID, userID).Delete(&guide.Vote{})
	if res.Error != nil {
		return fmt.Errorf("delete vote on guide %d: %w", guideID, res.Error)
	}
	if res.RowsAffected == 0 {
		return guide.ErrVoteNotFound
	}
	return nil
}

func (r *Postgres) get(tx *gorm.DB, id uint) (*guide.Guide, error) {
	var g guide.Guide
	err := tx.First(&g, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, guide.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get guide %d: %w", id, err)
	}
	return &g, nil
}

func (r *Postgres) loadAuthors(ctx context.Context, guides []guide.Guide) error {
	if len(guides) == 0 {
		return nil
	}
	ids := make([]uint, len(guides))
	for i := range guides {
		ids[i] = guides[i].AuthorID
	}
	var users []user.User
	if err := r.db.WithContext(ctx).Find(&users, ids).Error; err != nil {
		return fmt.Errorf("load guide authors: %w", err)
	}
	byID := make(map[uint]user.User, len(users))
	for _, u := range users {
		byID[u.ID] = u
	}
	for i := range guides {
		guides[i].Author = byID[guides[i].AuthorID]
	}
	return nil
}

func imageKeys(tx *gorm.DB, sectionIDs []uint) ([]string, error) {
	var keys []string
	if len(sectionIDs) == 0 {
		return keys, nil
	}
	err := tx.Model(&guide.Image{}).Where("section_id IN ?", sectionIDs).Pluck("object_key", &keys).Error
	return keys, err
}

func nextPosition(tx *gorm.DB) (int, error) {
	var next int
	if err := tx.Select("COALESCE(MAX(position) + 1, 0)").Scan(&next).Error; err != nil {
		return 0, fmt.Errorf("find next position: %w", err)
	}
	return next, nil
}

func ordered(tx *gorm.DB) *gorm.DB {
	return tx.Order("position").Order("id")
}
