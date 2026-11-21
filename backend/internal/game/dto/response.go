package dto

import "time"

type GameResponse struct {
	ID          uint          `json:"id" example:"1"`
	Title       string        `json:"title" example:"Portal 2"`
	Description string        `json:"description" example:"A first-person puzzle game built around a portal gun."`
	Price       int64         `json:"price" example:"1999"`
	Currency    string        `json:"currency" example:"USD"`
	ReleaseDate string        `json:"releaseDate" format:"date" example:"2011-04-19"`
	AgeRating   string        `json:"ageRating" example:"PEGI 12"`
	Publisher   GamePublisher `json:"publisher"`
	Genres      []GameGenre   `json:"genres"`
	CreatedAt   time.Time     `json:"createdAt" example:"2026-11-08T12:00:00Z"`
	UpdatedAt   time.Time     `json:"updatedAt" example:"2026-11-08T12:00:00Z"`
} // @name GameResponse

type GamePublisher struct {
	ID   uint   `json:"id" example:"1"`
	Name string `json:"name" example:"Valve"`
} // @name GamePublisher

type GameGenre struct {
	ID   uint   `json:"id" example:"2"`
	Name string `json:"name" example:"Puzzle"`
} // @name GameGenre

type GameListResponse struct {
	Items  []GameResponse `json:"items"`
	Total  int64          `json:"total" example:"42"`
	Limit  int            `json:"limit" example:"20"`
	Offset int            `json:"offset" example:"0"`
} // @name GameListResponse
