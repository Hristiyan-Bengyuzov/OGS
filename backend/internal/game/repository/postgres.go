package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"ogs/internal/game"
	"ogs/internal/genre"
	"ogs/internal/platform/crud"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var _ game.Repository = (*Postgres)(nil)

type Postgres struct {
	*crud.GormRepository[game.Game]
	db *gorm.DB
}

func NewPostgres(db *gorm.DB) *Postgres {
	return &Postgres{
		GormRepository: crud.NewGormRepository[game.Game](db, crud.GormConfig{
			Sortable: map[string]string{
				"id":          "id",
				"title":       "title",
				"price":       "price",
				"releaseDate": "release_date",
				"createdAt":   "created_at",
				"updatedAt":   "updated_at",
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
	byID := make(map[uint]*game.Game, len(loaded))
	for i := range loaded {
		byID[loaded[i].ID] = &loaded[i]
	}
	for i := range games {
		if l, ok := byID[games[i].ID]; ok {
			games[i].Publisher = l.Publisher
			games[i].Genres = l.Genres
		}
	}
	return nil
}

func (r *Postgres) withAssociations(tx *gorm.DB) *gorm.DB {
	return tx.Preload("Publisher").Preload("Genres", func(tx *gorm.DB) *gorm.DB {
		return tx.Order("genres.name")
	})
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func contains(s string) string {
	return "%" + likeEscaper.Replace(s) + "%"
}
