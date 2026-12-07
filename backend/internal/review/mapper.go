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
	var status *string
	if canManage(viewer, rv) {
		s := string(rv.Status)
		status = &s
	}
	return dto.ReviewResponse{
		ID:        rv.ID,
		GameID:    rv.GameID,
		Author:    dto.ReviewAuthor{ID: rv.UserID, Name: authorName(rv.User)},
		Rating:    rv.Rating,
		Text:      rv.Text,
		Status:    status,
		CreatedAt: rv.CreatedAt,
		UpdatedAt: rv.UpdatedAt,
	}
}

func toListResponse(reviews *GameReviews, opts crud.ListOptions, viewer auth.Identity) dto.ReviewListResponse {
	items := make([]dto.ReviewResponse, len(reviews.Page.Items))
	for i := range reviews.Page.Items {
		items[i] = toResponse(&reviews.Page.Items[i], viewer)
	}
	return dto.ReviewListResponse{
		Items:            items,
		Total:            reviews.Page.Total,
		Limit:            opts.Limit,
		Offset:           opts.Offset,
		AverageRating:    reviews.Summary.AverageRating,
		AverageSentiment: reviews.Summary.AverageSentiment,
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
