package publisher

import (
	"ogs/internal/platform/crud"
	"ogs/internal/publisher/dto"
)

func toResponse(p *Publisher) dto.PublisherResponse {
	return dto.PublisherResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Website:     p.Website,
		LogoURL:     p.LogoURL,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

func toListResponse(page crud.Page[Publisher], opts crud.ListOptions) dto.PublisherListResponse {
	items := make([]dto.PublisherResponse, len(page.Items))
	for i := range page.Items {
		items[i] = toResponse(&page.Items[i])
	}
	return dto.PublisherListResponse{
		Items:  items,
		Total:  page.Total,
		Limit:  opts.Limit,
		Offset: opts.Offset,
	}
}
