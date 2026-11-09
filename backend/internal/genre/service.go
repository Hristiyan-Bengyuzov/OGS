package genre

import (
	"context"
	"strings"

	"ogs/internal/genre/dto"
	"ogs/internal/platform/apperr"
	"ogs/internal/platform/crud"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, opts crud.ListOptions) (crud.Page[Genre], error) {
	return s.repo.List(ctx, opts)
}

func (s *Service) GetByID(ctx context.Context, id uint) (*Genre, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, req dto.CreateGenreRequest) (*Genre, error) {
	name, err := normalizeName(req.Name)
	if err != nil {
		return nil, err
	}

	g := &Genre{Name: name}
	if err := s.repo.Create(ctx, g); err != nil {
		return nil, err
	}
	return g, nil
}

func (s *Service) Update(ctx context.Context, id uint, req dto.UpdateGenreRequest) (*Genre, error) {
	name, err := normalizeName(req.Name)
	if err != nil {
		return nil, err
	}

	g, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	g.Name = name
	if err := s.repo.Update(ctx, g); err != nil {
		return nil, err
	}
	return g, nil
}

func (s *Service) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func normalizeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", apperr.Validation(map[string]string{"name": "is required"})
	}
	return name, nil
}
