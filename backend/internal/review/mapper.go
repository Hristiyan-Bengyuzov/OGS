package review

import (
	"unicode/utf8"

	"ogs/internal/platform/auth"
	"ogs/internal/platform/crud"
	"ogs/internal/review/dto"
	"ogs/internal/user"
)

const deletedAuthor = "Deleted user"

func toResponse(rv *Review, viewer auth.Identity) dto.ReviewResponse {
	return dto.ReviewResponse{
		ID:        rv.ID,
		GameID:    rv.GameID,
		Author:    dto.ReviewAuthor{ID: rv.UserID, Name: authorName(rv.User)},
		Rating:    rv.Rating,
		Text:      rv.Text,
		Status:    shownStatus(rv, viewer),
		CreatedAt: rv.CreatedAt,
		UpdatedAt: rv.UpdatedAt,
	}
}

func shownStatus(rv *Review, viewer auth.Identity) *string {
	status := string(rv.Status)
	switch {
	case isAdministrator(viewer):
	case rv.UserID == viewer.UserID:
		status = string(StatusPublished)
	default:
		return nil
	}
	return &status
}

func toListResponse(reviews *GameReviews, opts crud.ListOptions, viewer auth.Identity) dto.ReviewListResponse {
	items := make([]dto.ReviewResponse, len(reviews.Page.Items))
	for i := range reviews.Page.Items {
		items[i] = toResponse(&reviews.Page.Items[i], viewer)
	}
	var mine *dto.ReviewResponse
	if reviews.Mine != nil {
		m := toResponse(reviews.Mine, viewer)
		mine = &m
	}
	return dto.ReviewListResponse{
		Items:            items,
		Total:            reviews.Page.Total,
		Limit:            opts.Limit,
		Offset:           opts.Offset,
		AverageRating:    reviews.Summary.AverageRating,
		AverageSentiment: reviews.Summary.AverageSentiment,
		MyReview:         mine,
	}
}

func toModerationResponse(rv *Review) dto.ModerationReviewResponse {
	var outcome *string
	if rv.Analysis.Outcome != nil {
		o := string(*rv.Analysis.Outcome)
		outcome = &o
	}
	return dto.ModerationReviewResponse{
		ID:               rv.ID,
		Game:             dto.ModerationGame{ID: rv.GameID, Title: rv.Game.Title},
		Author:           dto.ReviewAuthor{ID: rv.UserID, Name: authorName(rv.User)},
		Rating:           rv.Rating,
		Text:             rv.Text,
		Status:           string(rv.Status),
		AbuseProbability: rv.Analysis.AbuseProbability,
		SentimentScore:   rv.Analysis.SentimentScore,
		Outcome:          outcome,
		DecisionSource:   string(rv.DecisionSource),
		ModeratedByID:    rv.ModeratedByID,
		ModeratedAt:      rv.ModeratedAt,
		CreatedAt:        rv.CreatedAt,
		UpdatedAt:        rv.UpdatedAt,
	}
}

func toModerationListResponse(page crud.Page[Review], opts crud.ListOptions) dto.ModerationListResponse {
	items := make([]dto.ModerationReviewResponse, len(page.Items))
	for i := range page.Items {
		items[i] = toModerationResponse(&page.Items[i])
	}
	return dto.ModerationListResponse{
		Items:  items,
		Total:  page.Total,
		Limit:  opts.Limit,
		Offset: opts.Offset,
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
