package dto

type CreateOrderRequest struct {
	GameIDs []uint `json:"gameIds" validate:"required,min=1,max=20,unique,dive,min=1" example:"1,2"`
} // @name CreateOrderRequest

type OrderFilter struct {
	UserID *uint  `query:"userId" validate:"omitempty,min=1"`
	Status string `query:"status" validate:"omitempty,oneof=pending paid cancelled"`
}
