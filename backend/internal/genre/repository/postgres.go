package repository

import (
	"context"
	"fmt"

	"ogs/internal/genre"
	"ogs/internal/platform/crud"

	"gorm.io/gorm"
)

var _ genre.Repository = (*Postgres)(nil)

const unlinkDeletedGames = "DELETE FROM game_genres USING games WHERE games.id = game_genres.game_id AND games.deleted_at IS NOT NULL AND game_genres.genre_id = ?"

type Postgres struct {
	*crud.GormRepository[genre.Genre]
	db *gorm.DB
}

func NewPostgres(db *gorm.DB) *Postgres {
	return &Postgres{
		GormRepository: crud.NewGormRepository[genre.Genre](db, crud.GormConfig{
			Sortable: map[string]string{
				"id":        "id",
				"name":      "name",
				"createdAt": "created_at",
				"updatedAt": "updated_at",
			},
			DefaultSort: "name",
			NotFound:    genre.ErrNotFound,
			Duplicate:   genre.ErrNameTaken,
			InUse:       genre.ErrInUse,
		}),
		db: db,
	}
}

func (r *Postgres) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(unlinkDeletedGames, id).Error; err != nil {
			return fmt.Errorf("unlink genre %d from deleted games: %w", id, err)
		}
		return NewPostgres(tx).GormRepository.Delete(ctx, id)
	})
}
