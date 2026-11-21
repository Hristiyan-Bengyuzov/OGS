package game

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ogs/internal/game/dto"
	"ogs/internal/platform/apperr"
	"ogs/internal/platform/crud"
	"ogs/internal/publisher"
)

const (
	dateLayout      = "2006-01-02"
	defaultCurrency = "USD"
)

type Publishers interface {
	GetByID(ctx context.Context, id uint) (*publisher.Publisher, error)
}

type Service struct {
	repo       Repository
	publishers Publishers
}

func NewService(repo Repository, publishers Publishers) *Service {
	return &Service{repo: repo, publishers: publishers}
}

func (s *Service) List(ctx context.Context, filter dto.GameFilter, opts crud.ListOptions) (crud.Page[Game], error) {
	if filter.MinPrice != nil && filter.MaxPrice != nil && *filter.MinPrice > *filter.MaxPrice {
		return crud.Page[Game]{}, apperr.Validation(map[string]string{"maxPrice": "must be greater than or equal to minPrice"})
	}
	return s.repo.ListFiltered(ctx, Filter{
		Search:      filter.Search,
		PublisherID: filter.PublisherID,
		GenreID:     filter.GenreID,
		MinPrice:    filter.MinPrice,
		MaxPrice:    filter.MaxPrice,
	}, opts)
}

func (s *Service) ListByPublisher(ctx context.Context, publisherID uint, opts crud.ListOptions) (crud.Page[Game], error) {
	if _, err := s.publishers.GetByID(ctx, publisherID); err != nil {
		return crud.Page[Game]{}, err
	}
	return s.repo.ListFiltered(ctx, Filter{PublisherID: &publisherID}, opts)
}

func (s *Service) GetByID(ctx context.Context, id uint) (*Game, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, req dto.CreateGameRequest) (*Game, error) {
	g := &Game{}
	if err := s.apply(ctx, g, req.GameFields); err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, g); err != nil {
		return nil, err
	}
	return g, nil
}

func (s *Service) Update(ctx context.Context, id uint, req dto.UpdateGameRequest) (*Game, error) {
	g, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.apply(ctx, g, req.GameFields); err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, g); err != nil {
		return nil, err
	}
	return g, nil
}

func (s *Service) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func (s *Service) apply(ctx context.Context, g *Game, in dto.GameFields) error {
	releaseDate, err := time.Parse(dateLayout, in.ReleaseDate)
	if err != nil {
		return fmt.Errorf("parse release date: %w", err)
	}

	p, err := s.publishers.GetByID(ctx, in.PublisherID)
	if errors.Is(err, publisher.ErrNotFound) {
		return apperr.Validation(map[string]string{"publisherId": "does not exist"})
	}
	if err != nil {
		return err
	}

	genres, err := s.repo.FindGenres(ctx, in.GenreIDs)
	if err != nil {
		return err
	}
	if len(genres) != len(in.GenreIDs) {
		return apperr.Validation(map[string]string{"genreIds": "contains a genre that does not exist"})
	}

	currency := in.Currency
	if currency == "" {
		currency = defaultCurrency
	}

	g.Title = in.Title
	g.Description = in.Description
	g.Price = *in.Price
	g.Currency = currency
	g.ReleaseDate = releaseDate
	g.AgeRating = in.AgeRating
	g.PublisherID = p.ID
	g.Publisher = *p
	g.Genres = genres
	return nil
}
