package dto

import "time"

type PublisherResponse struct {
	ID          uint      `json:"id" example:"1"`
	Name        string    `json:"name" example:"Valve"`
	Description string    `json:"description" example:"Developer of Half-Life and Portal"`
	Website     string    `json:"website" example:"https://www.valvesoftware.com"`
	LogoURL     string    `json:"logoUrl" example:"https://example.com/valve.png"`
	CreatedAt   time.Time `json:"createdAt" example:"2026-11-08T12:00:00Z"`
	UpdatedAt   time.Time `json:"updatedAt" example:"2026-11-08T12:00:00Z"`
} // @name PublisherResponse

type PublisherListResponse struct {
	Items  []PublisherResponse `json:"items"`
	Total  int64               `json:"total" example:"42"`
	Limit  int                 `json:"limit" example:"20"`
	Offset int                 `json:"offset" example:"0"`
} // @name PublisherListResponse
