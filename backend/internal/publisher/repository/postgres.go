package repository

import (
	"context"
	"fmt"

	"ogs/internal/platform/crud"
	"ogs/internal/publisher"

	"gorm.io/gorm"
)

var _ publisher.Repository = (*Postgres)(nil)

const withoutGames = "NOT EXISTS (SELECT 1 FROM games WHERE games.publisher_id = publishers.id AND games.deleted_at IS NULL)"

type Postgres struct {
	*crud.GormRepository[publisher.Publisher]
	db *gorm.DB
}

func NewPostgres(db *gorm.DB) *Postgres {
	return &Postgres{
		GormRepository: crud.NewGormRepository[publisher.Publisher](db, crud.GormConfig{
			Sortable: map[string]string{
				"id":        "id",
				"name":      "name",
				"createdAt": "created_at",
				"updatedAt": "updated_at",
			},
			DefaultSort: "name",
			NotFound:    publisher.ErrNotFound,
			Duplicate:   publisher.ErrNameTaken,
		}),
		db: db,
	}
}

func (r *Postgres) Delete(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Where(withoutGames).Delete(&publisher.Publisher{}, id)
	if res.Error != nil {
		return fmt.Errorf("delete publisher %d: %w", id, res.Error)
	}
	if res.RowsAffected > 0 {
		return nil
	}
	if _, err := r.GetByID(ctx, id); err != nil {
		return err
	}
	return publisher.ErrHasGames
}
