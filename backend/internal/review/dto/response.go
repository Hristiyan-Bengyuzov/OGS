package dto

import "time"

type ReviewResponse struct {
	ID        uint         `json:"id" example:"1"`
	GameID    uint         `json:"gameId" example:"1"`
	Author    ReviewAuthor `json:"author"`
	Rating    int          `json:"rating" example:"5"`
	Text      string       `json:"text" example:"Clever puzzles and a great story. The co-op mode alone is worth it."`
	Status    *string      `json:"status" enums:"published,flagged,hidden" example:"published"`
	CreatedAt time.Time    `json:"createdAt" example:"2026-11-08T12:00:00Z"`
	UpdatedAt time.Time    `json:"updatedAt" example:"2026-11-08T12:00:00Z"`
} // @name ReviewResponse

type ReviewAuthor struct {
	ID   uint   `json:"id" example:"2"`
	Name string `json:"name" example:"Jane D."`
} // @name ReviewAuthor

type ReviewListResponse struct {
	Items            []ReviewResponse `json:"items"`
	Total            int64            `json:"total" example:"42"`
	Limit            int              `json:"limit" example:"20"`
	Offset           int              `json:"offset" example:"0"`
	AverageRating    *float64         `json:"averageRating" example:"4.35"`
	AverageSentiment *float64         `json:"averageSentiment" example:"3.12"`
	MyReview         *ReviewResponse  `json:"myReview"`
} // @name ReviewListResponse
