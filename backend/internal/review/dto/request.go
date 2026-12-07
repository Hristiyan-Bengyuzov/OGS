package dto

type ReviewFields struct {
	Rating int    `json:"rating" validate:"required,min=1,max=5" example:"5"`
	Text   string `json:"text" validate:"required,max=5000" example:"Clever puzzles and a great story. The co-op mode alone is worth it."`
} // @name ReviewFields

type CreateReviewRequest struct {
	ReviewFields
} // @name CreateReviewRequest

type UpdateReviewRequest struct {
	ReviewFields
} // @name UpdateReviewRequest
