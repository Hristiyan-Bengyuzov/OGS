package dto

import "time"

type GenreResponse struct {
	ID        uint      `json:"id" example:"1"`
	Name      string    `json:"name" example:"Action"`
	CreatedAt time.Time `json:"createdAt" example:"2026-11-08T12:00:00Z"`
	UpdatedAt time.Time `json:"updatedAt" example:"2026-11-08T12:00:00Z"`
} // @name GenreResponse

type GenreListResponse struct {
	Items  []GenreResponse `json:"items"`
	Total  int64           `json:"total" example:"42"`
	Limit  int             `json:"limit" example:"20"`
	Offset int             `json:"offset" example:"0"`
} // @name GenreListResponse
