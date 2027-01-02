package dto

type CreateRefundRequest struct {
	OrderItemID uint   `json:"orderItemId" validate:"required" example:"1"`
	Reason      string `json:"reason" validate:"required,oneof=technical_problem not_as_described accidental_purchase other" example:"technical_problem"`
	Description string `json:"description" validate:"required,max=2000" example:"The game crashes every time I start the second chapter."`
} // @name CreateRefundRequest

type DecideRefundRequest struct {
	Decision string `json:"decision" validate:"required,oneof=approve reject" example:"approve"`
} // @name DecideRefundRequest

type RefundFilter struct {
	UserID *uint  `query:"userId" validate:"omitempty,min=1"`
	Status string `query:"status" validate:"omitempty,oneof=pending approved rejected failed"`
}
