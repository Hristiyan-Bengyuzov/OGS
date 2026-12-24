package seed

import (
	"context"
	"fmt"

	"ogs/internal/platform/crud"
	"ogs/internal/publisher"
)

var _ Seeder = (*Publishers)(nil)

type Publishers struct {
	service *publisher.Service
}

func NewPublishers(service *publisher.Service) *Publishers {
	return &Publishers{service: service}
}

func (s *Publishers) Name() string {
	return "publishers"
}

func (s *Publishers) Seed(ctx context.Context) (int, error) {
	existing, err := publisherIDs(ctx, s.service)
	if err != nil {
		return 0, err
	}
	created := 0
	for _, p := range publisherCatalog {
		if _, ok := existing[key(p.Name)]; ok {
			continue
		}
		if _, err := s.service.Create(ctx, p); err != nil {
			return created, fmt.Errorf("publisher %q: %w", p.Name, err)
		}
		created++
	}
	return created, nil
}

func publisherIDs(ctx context.Context, service *publisher.Service) (map[string]uint, error) {
	page, err := service.List(ctx, crud.ListOptions{})
	if err != nil {
		return nil, err
	}
	ids := make(map[string]uint, len(page.Items))
	for _, p := range page.Items {
		ids[key(p.Name)] = p.ID
	}
	return ids, nil
}
