package repository

import (
	"context"
	"errors"
	"fmt"

	"ogs/internal/game"
	"ogs/internal/library"
	"ogs/internal/platform/crud"

	"gorm.io/gorm"
)

var _ library.Repository = (*Postgres)(nil)

type Postgres struct {
	*crud.GormRepository[library.LibraryEntry]
	db *gorm.DB
}

func NewPostgres(db *gorm.DB) *Postgres {
	return &Postgres{
		GormRepository: crud.NewGormRepository[library.LibraryEntry](db, crud.GormConfig{
			Sortable: map[string]string{
				"id":            "id",
				"acquiredAt":    "created_at",
				"downloadCount": "download_count",
			},
			DefaultSort: "acquiredAt",
			NotFound:    library.ErrNotFound,
		}),
		db: db,
	}
}

func (r *Postgres) ListOwned(ctx context.Context, userID uint, opts crud.ListOptions) (crud.Page[library.LibraryEntry], error) {
	page, err := r.GormRepository.ListFiltered(ctx, opts, func(tx *gorm.DB) *gorm.DB {
		return tx.Where("user_id = ? AND revoked_at IS NULL", userID)
	})
	if err != nil {
		return crud.Page[library.LibraryEntry]{}, err
	}
	if err := r.loadGames(ctx, page.Items); err != nil {
		return crud.Page[library.LibraryEntry]{}, err
	}
	return page, nil
}

func (r *Postgres) FindByGame(ctx context.Context, userID, gameID uint) (*library.LibraryEntry, error) {
	var e library.LibraryEntry
	err := r.db.WithContext(ctx).Where("user_id = ? AND game_id = ?", userID, gameID).First(&e).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, library.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find library entry of user %d for game %d: %w", userID, gameID, err)
	}
	entries := []library.LibraryEntry{e}
	if err := r.loadGames(ctx, entries); err != nil {
		return nil, err
	}
	return &entries[0], nil
}

func (r *Postgres) CountDownload(ctx context.Context, entryID uint) error {
	res := r.db.WithContext(ctx).Model(&library.LibraryEntry{}).
		Where("id = ? AND revoked_at IS NULL", entryID).
		UpdateColumns(map[string]any{
			"download_count": gorm.Expr("download_count + 1"),
			"updated_at":     gorm.Expr("now()"),
		})
	if res.Error != nil {
		return fmt.Errorf("count download of library entry %d: %w", entryID, res.Error)
	}
	if res.RowsAffected == 0 {
		return library.ErrRevoked
	}
	return nil
}

func (r *Postgres) loadGames(ctx context.Context, entries []library.LibraryEntry) error {
	if len(entries) == 0 {
		return nil
	}
	ids := make([]uint, len(entries))
	for i := range entries {
		ids[i] = entries[i].GameID
	}
	var games []game.Game
	err := r.db.WithContext(ctx).Unscoped().
		Preload("Publisher", unscoped).Preload("Cover").Preload("File").
		Find(&games, ids).Error
	if err != nil {
		return fmt.Errorf("load library games: %w", err)
	}
	byID := make(map[uint]game.Game, len(games))
	for _, g := range games {
		byID[g.ID] = g
	}
	for i := range entries {
		entries[i].Game = byID[entries[i].GameID]
	}
	return nil
}

func unscoped(tx *gorm.DB) *gorm.DB {
	return tx.Unscoped()
}
