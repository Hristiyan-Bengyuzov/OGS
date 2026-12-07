package guide

import (
	"unicode/utf8"

	"ogs/internal/guide/dto"
	"ogs/internal/platform/crud"
	"ogs/internal/user"
)

const deletedAuthor = "Deleted user"

func toSummary(g *Guide, votes Votes) dto.GuideSummaryResponse {
	return dto.GuideSummaryResponse{
		ID:              g.ID,
		GameID:          g.GameID,
		Title:           g.Title,
		Category:        string(g.Category),
		Author:          dto.GuideAuthor{ID: g.AuthorID, Name: authorName(g.Author)},
		ViewCount:       g.ViewCount,
		HelpfulVotes:    votes.Helpful,
		NotHelpfulVotes: votes.NotHelpful,
		CreatedAt:       g.CreatedAt,
		UpdatedAt:       g.UpdatedAt,
	}
}

func toResponse(d *Details, imageURL func(key string) string) dto.GuideResponse {
	sections := make([]dto.SectionResponse, len(d.Guide.Sections))
	for i := range d.Guide.Sections {
		sections[i] = toSectionResponse(&d.Guide.Sections[i], imageURL)
	}
	return dto.GuideResponse{
		GuideSummaryResponse: toSummary(d.Guide, d.Votes),
		Sections:             sections,
		MyVote:               d.Votes.Mine,
	}
}

func toListResponse(l *Listing, opts crud.ListOptions) dto.GuideListResponse {
	items := make([]dto.GuideSummaryResponse, len(l.Page.Items))
	for i := range l.Page.Items {
		g := &l.Page.Items[i]
		items[i] = toSummary(g, l.Votes[g.ID])
	}
	return dto.GuideListResponse{
		Items:  items,
		Total:  l.Page.Total,
		Limit:  opts.Limit,
		Offset: opts.Offset,
	}
}

func toSectionResponse(s *Section, imageURL func(key string) string) dto.SectionResponse {
	images := make([]dto.ImageResponse, len(s.Images))
	for i := range s.Images {
		images[i] = toImageResponse(&s.Images[i], imageURL)
	}
	return dto.SectionResponse{
		ID:        s.ID,
		Position:  s.Position,
		Title:     s.Title,
		Body:      s.Body,
		Images:    images,
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
	}
}

func toImageResponse(img *Image, imageURL func(key string) string) dto.ImageResponse {
	return dto.ImageResponse{
		ID:          img.ID,
		Position:    img.Position,
		URL:         imageURL(img.ObjectKey),
		ContentType: img.ContentType,
		Size:        img.Size,
		CreatedAt:   img.CreatedAt,
		UpdatedAt:   img.UpdatedAt,
	}
}

func toVotesResponse(guideID uint, v Votes) dto.VotesResponse {
	return dto.VotesResponse{
		GuideID:         guideID,
		HelpfulVotes:    v.Helpful,
		NotHelpfulVotes: v.NotHelpful,
		MyVote:          v.Mine,
	}
}

func authorName(u user.User) string {
	if u.ID == 0 {
		return deletedAuthor
	}
	initial, size := utf8.DecodeRuneInString(u.LastName)
	if size == 0 {
		return u.FirstName
	}
	return u.FirstName + " " + string(initial) + "."
}
