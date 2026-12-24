package seed

import (
	"context"
	"fmt"
	"strings"

	"ogs/internal/genre"
	"ogs/internal/genre/dto"
	"ogs/internal/platform/crud"
)

var _ Seeder = (*Genres)(nil)

type Genres struct {
	service *genre.Service
}

func NewGenres(service *genre.Service) *Genres {
	return &Genres{service: service}
}

func (s *Genres) Name() string {
	return "genres"
}

func (s *Genres) Seed(ctx context.Context) (int, error) {
	existing, err := genreIDs(ctx, s.service)
	if err != nil {
		return 0, err
	}
	created := 0
	for _, name := range genreCatalog {
		if _, ok := existing[key(name)]; ok {
			continue
		}
		if _, err := s.service.Create(ctx, dto.CreateGenreRequest{Name: name}); err != nil {
			return created, fmt.Errorf("genre %q: %w", name, err)
		}
		created++
	}
	return created, nil
}

func genreIDs(ctx context.Context, service *genre.Service) (map[string]uint, error) {
	page, err := service.List(ctx, crud.ListOptions{})
	if err != nil {
		return nil, err
	}
	ids := make(map[string]uint, len(page.Items))
	for _, g := range page.Items {
		ids[key(g.Name)] = g.ID
	}
	return ids, nil
}

func key(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}
