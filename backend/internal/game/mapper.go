package game

import (
	"ogs/internal/game/dto"
	"ogs/internal/platform/crud"
)

func toResponse(g *Game, coverURL func(key string) string) dto.GameResponse {
	genres := make([]dto.GameGenre, len(g.Genres))
	for i, gn := range g.Genres {
		genres[i] = dto.GameGenre{ID: gn.ID, Name: gn.Name}
	}
	var cover *string
	if g.Cover != nil {
		url := coverURL(g.Cover.ObjectKey)
		cover = &url
	}
	var file *dto.GameFile
	if g.File != nil {
		file = &dto.GameFile{
			FileName:    g.File.FileName,
			Size:        g.File.Size,
			ContentType: g.File.ContentType,
			Checksum:    g.File.Checksum,
			UpdatedAt:   g.File.UpdatedAt,
		}
	}
	return dto.GameResponse{
		ID:               g.ID,
		Title:            g.Title,
		Description:      g.Description,
		Price:            g.Price,
		AverageRating:    g.Rating.Average,
		AverageSentiment: g.Rating.Sentiment,
		ReviewCount:      g.Rating.ReviewCount,
		Currency:         g.Currency,
		ReleaseDate:      g.ReleaseDate.Format(dateLayout),
		AgeRating:        g.AgeRating,
		Publisher:        dto.GamePublisher{ID: g.Publisher.ID, Name: g.Publisher.Name},
		Genres:           genres,
		CoverURL:         cover,
		File:             file,
		CreatedAt:        g.CreatedAt,
		UpdatedAt:        g.UpdatedAt,
	}
}

func toSuggestionsResponse(gameID uint, s *GenreSuggestions) dto.GenreSuggestionsResponse {
	items := make([]dto.GenreSuggestionResponse, len(s.Items))
	for i, item := range s.Items {
		items[i] = dto.GenreSuggestionResponse{
			GenreID:     item.Genre.ID,
			Name:        item.Genre.Name,
			Probability: item.Probability,
			Suggested:   item.Suggested,
			Assigned:    item.Assigned,
		}
	}
	return dto.GenreSuggestionsResponse{
		GameID:      gameID,
		Available:   s.Available,
		Threshold:   suggestThreshold,
		Suggestions: items,
	}
}

func toListResponse(page crud.Page[Game], opts crud.ListOptions, coverURL func(key string) string) dto.GameListResponse {
	items := make([]dto.GameResponse, len(page.Items))
	for i := range page.Items {
		items[i] = toResponse(&page.Items[i], coverURL)
	}
	return dto.GameListResponse{
		Items:  items,
		Total:  page.Total,
		Limit:  opts.Limit,
		Offset: opts.Offset,
	}
}
