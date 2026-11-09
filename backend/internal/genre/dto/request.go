package dto

type CreateGenreRequest struct {
	Name string `json:"name" validate:"required,max=100" example:"Action"`
} // @name CreateGenreRequest

type UpdateGenreRequest struct {
	Name string `json:"name" validate:"required,max=100" example:"Role-playing"`
} // @name UpdateGenreRequest
