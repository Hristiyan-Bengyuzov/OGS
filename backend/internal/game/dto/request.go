package dto

type CreateGameRequest struct {
	Title       string `json:"title" validate:"required,max=200" example:"Portal 2"`
	Description string `json:"description" example:"A first-person puzzle game built around a portal gun."`
	Price       *int64 `json:"price" validate:"required,min=0" example:"1999"`
	Currency    string `json:"currency" validate:"omitempty,iso4217" example:"USD"`
	ReleaseDate string `json:"releaseDate" validate:"required" format:"date" example:"2011-04-19"`
	AgeRating   string `json:"ageRating" validate:"omitempty,max=10" example:"PEGI 12"`
	PublisherID uint   `json:"publisherId" validate:"required" example:"1"`
	GenreIDs    []uint `json:"genreIds" validate:"max=20,dive,required" example:"1,2"`
} // @name CreateGameRequest

type UpdateGameRequest struct {
	Title       string `json:"title" validate:"required,max=200" example:"Portal 2"`
	Description string `json:"description" example:"A first-person puzzle game built around a portal gun."`
	Price       *int64 `json:"price" validate:"required,min=0" example:"999"`
	Currency    string `json:"currency" validate:"omitempty,iso4217" example:"USD"`
	ReleaseDate string `json:"releaseDate" validate:"required" format:"date" example:"2011-04-19"`
	AgeRating   string `json:"ageRating" validate:"omitempty,max=10" example:"PEGI 12"`
	PublisherID uint   `json:"publisherId" validate:"required" example:"1"`
	GenreIDs    []uint `json:"genreIds" validate:"max=20,dive,required" example:"1,2"`
} // @name UpdateGameRequest

type GameFilter struct {
	Search      string `query:"search" validate:"max=200"`
	PublisherID *uint  `query:"publisherId" validate:"omitempty,min=1"`
	GenreID     *uint  `query:"genreId" validate:"omitempty,min=1"`
	MinPrice    *int64 `query:"minPrice" validate:"omitempty,min=0"`
	MaxPrice    *int64 `query:"maxPrice" validate:"omitempty,min=0"`
}
