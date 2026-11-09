package dto

import "time"

type GenreResponse struct {
	ID        uint      `json:"id" example:"1"`
	Name      string    `json:"name" example:"Action"`
	CreatedAt time.Time `json:"createdAt" example:"2026-11-08T12:00:00Z"`
	UpdatedAt time.Time `json:"updatedAt" example:"2026-11-08T12:00:00Z"`
} // @name GenreResponse
