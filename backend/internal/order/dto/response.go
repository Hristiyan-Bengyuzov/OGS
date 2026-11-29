package dto

import "time"

type OrderResponse struct {
	ID          uint                `json:"id" example:"1"`
	UserID      uint                `json:"userId" example:"2"`
	Status      string              `json:"status" enums:"pending,paid,cancelled" example:"paid"`
	TotalAmount int64               `json:"totalAmount" example:"1999"`
	Currency    string              `json:"currency" example:"EUR"`
	PaidAt      *time.Time          `json:"paidAt" example:"2026-11-08T12:05:00Z"`
	Items       []OrderItemResponse `json:"items"`
	ReceiptIDs  []uint              `json:"receiptIds" example:"1"`
	CreatedAt   time.Time           `json:"createdAt" example:"2026-11-08T12:00:00Z"`
	UpdatedAt   time.Time           `json:"updatedAt" example:"2026-11-08T12:05:00Z"`
} // @name OrderResponse

type OrderItemResponse struct {
	ID        uint   `json:"id" example:"1"`
	GameID    uint   `json:"gameId" example:"1"`
	GameTitle string `json:"gameTitle" example:"Portal 2"`
	Price     int64  `json:"price" example:"1999"`
} // @name OrderItemResponse

type CheckoutResponse struct {
	Order       OrderResponse `json:"order"`
	CheckoutURL *string       `json:"checkoutUrl" example:"https://checkout.stripe.com/c/pay/cs_test_a1b2c3"`
} // @name CheckoutResponse

type OrderListResponse struct {
	Items  []OrderResponse `json:"items"`
	Total  int64           `json:"total" example:"42"`
	Limit  int             `json:"limit" example:"20"`
	Offset int             `json:"offset" example:"0"`
} // @name OrderListResponse
