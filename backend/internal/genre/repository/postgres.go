package repository

import (
	"ogs/internal/genre"
	"ogs/internal/platform/crud"

	"gorm.io/gorm"
)

var _ genre.Repository = (*Postgres)(nil)

type Postgres struct {
	*crud.GormRepository[genre.Genre]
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
	}
}
