package genre

import (
	"ogs/internal/genre/dto"
	"ogs/internal/platform/crud"
)

func toResponse(g *Genre) dto.GenreResponse {
	return dto.GenreResponse{
		ID:        g.ID,
		Name:      g.Name,
		CreatedAt: g.CreatedAt,
		UpdatedAt: g.UpdatedAt,
	}
}

func toListResponse(page crud.Page[Genre], opts crud.ListOptions) dto.GenreListResponse {
	items := make([]dto.GenreResponse, len(page.Items))
	for i := range page.Items {
		items[i] = toResponse(&page.Items[i])
	}
	return dto.GenreListResponse{
		Items:  items,
		Total:  page.Total,
		Limit:  opts.Limit,
		Offset: opts.Offset,
	}
}
