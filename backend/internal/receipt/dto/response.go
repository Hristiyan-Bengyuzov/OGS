package dto

import "time"

type ReceiptResponse struct {
	ID              uint                  `json:"id" example:"1"`
	Number          string                `json:"number" example:"OGS-000123"`
	Kind            string                `json:"kind" enums:"purchase,refund" example:"purchase"`
	OrderID         uint                  `json:"orderId" example:"1"`
	RefundRequestID *uint                 `json:"refundRequestId" example:"3"`
	UserID          uint                  `json:"userId" example:"2"`
	BillingName     string                `json:"billingName" example:"Jane Doe"`
	BillingEmail    string                `json:"billingEmail" example:"jane.doe@example.com"`
	BillingCountry  *string               `json:"billingCountry" example:"BG"`
	Currency        string                `json:"currency" example:"EUR"`
	Subtotal        int64                 `json:"subtotal" example:"1666"`
	TaxRate         int                   `json:"taxRate" example:"2000"`
	TaxAmount       int64                 `json:"taxAmount" example:"333"`
	Total           int64                 `json:"total" example:"1999"`
	PaymentMethod   string                `json:"paymentMethod" example:"card"`
	CardBrand       *string               `json:"cardBrand" example:"visa"`
	CardLast4       *string               `json:"cardLast4" example:"4242"`
	IssuedAt        time.Time             `json:"issuedAt" example:"2026-11-08T12:05:00Z"`
	Items           []ReceiptItemResponse `json:"items"`
} // @name ReceiptResponse

type ReceiptItemResponse struct {
	OrderItemID   uint   `json:"orderItemId" example:"1"`
	GameTitle     string `json:"gameTitle" example:"Portal 2"`
	PublisherName string `json:"publisherName" example:"Valve"`
	Amount        int64  `json:"amount" example:"1999"`
} // @name ReceiptItemResponse

type ReceiptListResponse struct {
	Items  []ReceiptResponse `json:"items"`
	Total  int64             `json:"total" example:"42"`
	Limit  int               `json:"limit" example:"20"`
	Offset int               `json:"offset" example:"0"`
} // @name ReceiptListResponse
