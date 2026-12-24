package seed

import (
	"context"
	"fmt"

	"ogs/internal/game"
	"ogs/internal/game/dto"
	"ogs/internal/genre"
	"ogs/internal/platform/crud"
	"ogs/internal/publisher"
)

var _ Seeder = (*Games)(nil)

type Games struct {
	service    *game.Service
	genres     *genre.Service
	publishers *publisher.Service
}

func NewGames(service *game.Service, genres *genre.Service, publishers *publisher.Service) *Games {
	return &Games{service: service, genres: genres, publishers: publishers}
}

func (s *Games) Name() string {
	return "games"
}

func (s *Games) Seed(ctx context.Context) (int, error) {
	existing, err := gamesByTitle(ctx, s.service)
	if err != nil {
		return 0, err
	}
	genres, err := genreIDs(ctx, s.genres)
	if err != nil {
		return 0, err
	}
	publishers, err := publisherIDs(ctx, s.publishers)
	if err != nil {
		return 0, err
	}

	created := 0
	for _, entry := range gameCatalog {
		if _, ok := existing[key(entry.title)]; ok {
			continue
		}
		publisherID, ok := publishers[key(entry.publisher)]
		if !ok {
			return created, fmt.Errorf("game %q: publisher %q does not exist", entry.title, entry.publisher)
		}
		ids := make([]uint, 0, len(entry.genres))
		for _, name := range entry.genres {
			id, ok := genres[key(name)]
			if !ok {
				return created, fmt.Errorf("game %q: genre %q does not exist", entry.title, name)
			}
			ids = append(ids, id)
		}
		_, err := s.service.Create(ctx, dto.CreateGameRequest{GameFields: dto.GameFields{
			Title:       entry.title,
			Description: entry.description,
			Price:       &entry.price,
			ReleaseDate: entry.released,
			AgeRating:   entry.ageRating,
			PublisherID: publisherID,
			GenreIDs:    ids,
		}})
		if err != nil {
			return created, fmt.Errorf("game %q: %w", entry.title, err)
		}
		created++
	}
	return created, nil
}

func gamesByTitle(ctx context.Context, service *game.Service) (map[string]game.Game, error) {
	page, err := service.List(ctx, dto.GameFilter{}, crud.ListOptions{})
	if err != nil {
		return nil, err
	}
	games := make(map[string]game.Game, len(page.Items))
	for _, g := range page.Items {
		games[key(g.Title)] = g
	}
	return games, nil
}
