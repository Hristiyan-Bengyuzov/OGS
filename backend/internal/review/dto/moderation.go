package dto

import "time"

type ModerationFilter struct {
	Status         string `query:"status" validate:"omitempty,oneof=flagged hidden"`
	DecisionSource string `query:"decisionSource" validate:"omitempty,oneof=policy ai admin"`
}

type ModerateReviewRequest struct {
	ReviewID uint   `json:"reviewId" validate:"required" example:"1"`
	Decision string `json:"decision" validate:"required,oneof=approve hide" example:"approve"`
} // @name ModerateReviewRequest

type ModerationReviewResponse struct {
	ID               uint           `json:"id" example:"1"`
	Game             ModerationGame `json:"game"`
	Author           ReviewAuthor   `json:"author"`
	Rating           int            `json:"rating" example:"1"`
	Text             string         `json:"text" example:"Worst developers ever, what a bunch of clowns."`
	Status           string         `json:"status" enums:"published,flagged,hidden" example:"flagged"`
	AbuseProbability *float64       `json:"abuseProbability" example:"0.55"`
	SentimentScore   *float64       `json:"sentimentScore" example:"0.3"`
	Outcome          *string        `json:"outcome" enums:"auto,escalated" example:"escalated"`
	DecisionSource   string         `json:"decisionSource" enums:"policy,ai,admin" example:"ai"`
	ModeratedByID    *uint          `json:"moderatedById" example:"1"`
	ModeratedAt      *time.Time     `json:"moderatedAt" example:"2026-11-08T13:00:00Z"`
	CreatedAt        time.Time      `json:"createdAt" example:"2026-11-08T12:00:00Z"`
	UpdatedAt        time.Time      `json:"updatedAt" example:"2026-11-08T12:00:00Z"`
} // @name ModerationReviewResponse

type ModerationGame struct {
	ID    uint   `json:"id" example:"1"`
	Title string `json:"title" example:"Portal 2"`
} // @name ModerationGame

type ModerationListResponse struct {
	Items  []ModerationReviewResponse `json:"items"`
	Total  int64                      `json:"total" example:"7"`
	Limit  int                        `json:"limit" example:"20"`
	Offset int                        `json:"offset" example:"0"`
} // @name ModerationListResponse
