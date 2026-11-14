package publisher

import (
	"context"

	"ogs/internal/platform/crud"
	"ogs/internal/publisher/dto"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, opts crud.ListOptions) (crud.Page[Publisher], error) {
	return s.repo.List(ctx, opts)
}

func (s *Service) GetByID(ctx context.Context, id uint) (*Publisher, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, req dto.CreatePublisherRequest) (*Publisher, error) {
	p := &Publisher{
		Name:        req.Name,
		Description: req.Description,
		Website:     req.Website,
		LogoURL:     req.LogoURL,
	}
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) Update(ctx context.Context, id uint, req dto.UpdatePublisherRequest) (*Publisher, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	p.Name = req.Name
	p.Description = req.Description
	p.Website = req.Website
	p.LogoURL = req.LogoURL
	if err := s.repo.Update(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}
