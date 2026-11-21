package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"ogs/internal/platform/crud"
	"ogs/internal/user"

	"gorm.io/gorm"
)

var _ user.Repository = (*Postgres)(nil)

type Postgres struct {
	*crud.GormRepository[user.User]
	db *gorm.DB
}

func NewPostgres(db *gorm.DB) *Postgres {
	return &Postgres{
		GormRepository: crud.NewGormRepository[user.User](db, crud.GormConfig{
			Sortable: map[string]string{
				"id":        "id",
				"email":     "email",
				"firstName": "first_name",
				"lastName":  "last_name",
				"role":      "role",
				"createdAt": "created_at",
				"updatedAt": "updated_at",
			},
			DefaultSort: "email",
			NotFound:    user.ErrNotFound,
			Duplicate:   user.ErrEmailTaken,
		}),
		db: db,
	}
}

func (r *Postgres) ListFiltered(ctx context.Context, filter user.Filter, opts crud.ListOptions) (crud.Page[user.User], error) {
	return r.GormRepository.ListFiltered(ctx, opts, func(tx *gorm.DB) *gorm.DB {
		if filter.Email != "" {
			tx = tx.Where("email ILIKE ?", contains(filter.Email))
		}
		if filter.FirstName != "" {
			tx = tx.Where("first_name ILIKE ?", contains(filter.FirstName))
		}
		if filter.LastName != "" {
			tx = tx.Where("last_name ILIKE ?", contains(filter.LastName))
		}
		if filter.Role != "" {
			tx = tx.Where("role = ?", filter.Role)
		}
		return tx
	})
}

func (r *Postgres) GetByEmail(ctx context.Context, email string) (*user.User, error) {
	var u user.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, user.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by email: %w", err)
	}
	return &u, nil
}

func (r *Postgres) CountByRole(ctx context.Context, role user.Role) (int64, error) {
	var n int64
	if err := r.db.WithContext(ctx).Model(&user.User{}).Where("role = ?", role).Count(&n).Error; err != nil {
		return 0, fmt.Errorf("count users by role: %w", err)
	}
	return n, nil
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func contains(s string) string {
	return "%" + likeEscaper.Replace(s) + "%"
}
