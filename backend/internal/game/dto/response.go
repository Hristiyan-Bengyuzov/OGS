package dto

import "time"

type GameResponse struct {
	ID               uint          `json:"id" example:"1"`
	Title            string        `json:"title" example:"Portal 2"`
	Description      string        `json:"description" example:"A first-person puzzle game built around a portal gun."`
	Price            int64         `json:"price" example:"1999"`
	AverageRating    *float64      `json:"averageRating" example:"4.35"`
	AverageSentiment *float64      `json:"averageSentiment" example:"3.12"`
	ReviewCount      int64         `json:"reviewCount" example:"42"`
	Currency         string        `json:"currency" example:"USD"`
	ReleaseDate      string        `json:"releaseDate" format:"date" example:"2011-04-19"`
	AgeRating        string        `json:"ageRating" example:"PEGI 12"`
	Publisher        GamePublisher `json:"publisher"`
	Genres           []GameGenre   `json:"genres"`
	CoverURL         *string       `json:"coverUrl" example:"http://localhost:9000/ogs-public/covers/1/9f1c2e7a4b5d6c8e0f1a2b3c4d5e6f70.png"`
	File             *GameFile     `json:"file"`
	CreatedAt        time.Time     `json:"createdAt" example:"2026-11-08T12:00:00Z"`
	UpdatedAt        time.Time     `json:"updatedAt" example:"2026-11-08T12:00:00Z"`
} // @name GameResponse

type GameFile struct {
	FileName    string    `json:"fileName" example:"portal2-setup.zip"`
	Size        int64     `json:"size" example:"104857600"`
	ContentType string    `json:"contentType" example:"application/zip"`
	Checksum    string    `json:"checksum" example:"9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"`
	UpdatedAt   time.Time `json:"updatedAt" example:"2026-11-08T12:00:00Z"`
} // @name GameFile

type GamePublisher struct {
	ID   uint   `json:"id" example:"1"`
	Name string `json:"name" example:"Valve"`
} // @name GamePublisher

type GameGenre struct {
	ID   uint   `json:"id" example:"2"`
	Name string `json:"name" example:"Puzzle"`
} // @name GameGenre

type GenreSuggestionResponse struct {
	GenreID     uint    `json:"genreId" example:"2"`
	Name        string  `json:"name" example:"Puzzle"`
	Probability float64 `json:"probability" example:"0.93"`
	Suggested   bool    `json:"suggested" example:"true"`
	Assigned    bool    `json:"assigned" example:"false"`
} // @name GenreSuggestionResponse

type GenreSuggestionsResponse struct {
	GameID      uint                      `json:"gameId" example:"1"`
	Available   bool                      `json:"available" example:"true"`
	Threshold   float64                   `json:"threshold" example:"0.5"`
	Suggestions []GenreSuggestionResponse `json:"suggestions"`
} // @name GenreSuggestionsResponse

type GameListResponse struct {
	Items  []GameResponse `json:"items"`
	Total  int64          `json:"total" example:"42"`
	Limit  int            `json:"limit" example:"20"`
	Offset int            `json:"offset" example:"0"`
} // @name GameListResponse
