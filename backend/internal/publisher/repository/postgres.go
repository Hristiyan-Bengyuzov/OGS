package repository

import (
	"ogs/internal/platform/crud"
	"ogs/internal/publisher"

	"gorm.io/gorm"
)

var _ publisher.Repository = (*Postgres)(nil)

type Postgres struct {
	*crud.GormRepository[publisher.Publisher]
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
			InUse:       publisher.ErrHasGames,
		}),
	}
}
