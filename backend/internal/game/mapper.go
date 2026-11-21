package game

import (
	"ogs/internal/game/dto"
	"ogs/internal/platform/crud"
)

func toResponse(g *Game) dto.GameResponse {
	genres := make([]dto.GameGenre, len(g.Genres))
	for i, gn := range g.Genres {
		genres[i] = dto.GameGenre{ID: gn.ID, Name: gn.Name}
	}
	return dto.GameResponse{
		ID:          g.ID,
		Title:       g.Title,
		Description: g.Description,
		Price:       g.Price,
		Currency:    g.Currency,
		ReleaseDate: g.ReleaseDate.Format(dateLayout),
		AgeRating:   g.AgeRating,
		Publisher:   dto.GamePublisher{ID: g.Publisher.ID, Name: g.Publisher.Name},
		Genres:      genres,
		CreatedAt:   g.CreatedAt,
		UpdatedAt:   g.UpdatedAt,
	}
}

func toListResponse(page crud.Page[Game], opts crud.ListOptions) dto.GameListResponse {
	items := make([]dto.GameResponse, len(page.Items))
	for i := range page.Items {
		items[i] = toResponse(&page.Items[i])
	}
	return dto.GameListResponse{
		Items:  items,
		Total:  page.Total,
		Limit:  opts.Limit,
		Offset: opts.Offset,
	}
}
