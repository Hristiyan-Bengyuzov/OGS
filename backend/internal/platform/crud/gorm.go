package crud

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"ogs/internal/platform/apperr"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type GormConfig struct {
	Sortable    map[string]string
	DefaultSort string
	NotFound    error
	Duplicate   error
	InUse       error
}

type GormRepository[T any] struct {
	db  *gorm.DB
	cfg GormConfig
}

func NewGormRepository[T any](db *gorm.DB, cfg GormConfig) *GormRepository[T] {
	if cfg.NotFound == nil {
		panic(fmt.Sprintf("crud: GormConfig.NotFound is required for %T", *new(T)))
	}
	if _, ok := cfg.Sortable[cfg.DefaultSort]; cfg.DefaultSort != "" && !ok {
		panic(fmt.Sprintf("crud: GormConfig.DefaultSort %q for %T is not in Sortable", cfg.DefaultSort, *new(T)))
	}
	return &GormRepository[T]{db: db, cfg: cfg}
}

func (r *GormRepository[T]) List(ctx context.Context, opts ListOptions) (Page[T], error) {
	return r.ListFiltered(ctx, opts)
}

func (r *GormRepository[T]) ListFiltered(ctx context.Context, opts ListOptions, filters ...func(*gorm.DB) *gorm.DB) (Page[T], error) {
	column, err := r.sortColumn(opts.OrderBy)
	if err != nil {
		return Page[T]{}, err
	}

	tx := r.db.WithContext(ctx)
	for _, filter := range filters {
		tx = filter(tx)
	}
	tx = tx.Session(&gorm.Session{})

	var total int64
	if err := tx.Model(new(T)).Count(&total).Error; err != nil {
		return Page[T]{}, fmt.Errorf("count %T: %w", *new(T), err)
	}

	query := tx.Order(clause.OrderByColumn{Column: clause.Column{Name: column}, Desc: opts.Order == Desc})
	if column != "id" {
		query = query.Order("id")
	}
	if opts.Limit > 0 {
		query = query.Limit(opts.Limit)
	}
	if opts.Offset > 0 {
		query = query.Offset(opts.Offset)
	}

	items := []T{}
	if err := query.Find(&items).Error; err != nil {
		return Page[T]{}, fmt.Errorf("list %T: %w", *new(T), err)
	}
	return Page[T]{Items: items, Total: total}, nil
}

func (r *GormRepository[T]) GetByID(ctx context.Context, id uint) (*T, error) {
	var entity T
	err := r.db.WithContext(ctx).First(&entity, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, r.cfg.NotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get %T %d: %w", entity, id, err)
	}
	return &entity, nil
}

func (r *GormRepository[T]) Create(ctx context.Context, entity *T) error {
	if err := r.db.WithContext(ctx).Create(entity).Error; err != nil {
		return r.translate(err, fmt.Sprintf("create %T", *entity))
	}
	return nil
}

func (r *GormRepository[T]) Update(ctx context.Context, entity *T) error {
	res := r.db.WithContext(ctx).Model(entity).
		Select("*").
		Omit("id", "created_at", clause.Associations).
		Updates(entity)
	if res.Error != nil {
		return r.translate(res.Error, fmt.Sprintf("update %T", *entity))
	}
	if res.RowsAffected == 0 {
		return r.cfg.NotFound
	}
	return nil
}

func (r *GormRepository[T]) Delete(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Delete(new(T), id)
	if isForeignKeyViolation(res.Error) && r.cfg.InUse != nil {
		return r.cfg.InUse
	}
	if res.Error != nil {
		return fmt.Errorf("delete %T %d: %w", *new(T), id, res.Error)
	}
	if res.RowsAffected == 0 {
		return r.cfg.NotFound
	}
	return nil
}

func (r *GormRepository[T]) sortColumn(orderBy string) (string, error) {
	if orderBy == "" {
		orderBy = r.cfg.DefaultSort
	}
	if orderBy == "" {
		return "id", nil
	}
	column, ok := r.cfg.Sortable[orderBy]
	if !ok {
		allowed := strings.Join(slices.Sorted(maps.Keys(r.cfg.Sortable)), ", ")
		return "", apperr.Validation(map[string]string{"orderBy": "must be one of: " + allowed})
	}
	return column, nil
}

func (r *GormRepository[T]) translate(err error, op string) error {
	if errors.Is(err, gorm.ErrDuplicatedKey) && r.cfg.Duplicate != nil {
		return r.cfg.Duplicate
	}
	return fmt.Errorf("%s: %w", op, err)
}

func isForeignKeyViolation(err error) bool {
	if errors.Is(err, gorm.ErrForeignKeyViolated) {
		return true
	}
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23001"
}
