package dto

import "time"

type RefundResponse struct {
	ID             uint            `json:"id" example:"1"`
	UserID         uint            `json:"userId" example:"2"`
	OrderID        uint            `json:"orderId" example:"1"`
	OrderItemID    uint            `json:"orderItemId" example:"1"`
	Game           RefundGame      `json:"game"`
	Amount         int64           `json:"amount" example:"1999"`
	Currency       string          `json:"currency" example:"EUR"`
	Reason         string          `json:"reason" enums:"technical_problem,not_as_described,accidental_purchase,other" example:"technical_problem"`
	Description    string          `json:"description" example:"The game crashes every time I start the second chapter."`
	Status         string          `json:"status" enums:"pending,approved,rejected,failed" example:"pending"`
	DecisionSource *string         `json:"decisionSource" enums:"policy,ai,admin" example:"admin"`
	DecidedByID    *uint           `json:"decidedById" example:"1"`
	DecidedAt      *time.Time      `json:"decidedAt" example:"2026-11-08T13:00:00Z"`
	Analysis       *RefundAnalysis `json:"analysis"`
	Customer       *RefundCustomer `json:"customer"`
	CreatedAt      time.Time       `json:"createdAt" example:"2026-11-08T12:00:00Z"`
	UpdatedAt      time.Time       `json:"updatedAt" example:"2026-11-08T12:00:00Z"`
} // @name RefundResponse

type RefundGame struct {
	ID    uint   `json:"id" example:"1"`
	Title string `json:"title" example:"Portal 2"`
} // @name RefundGame

type RefundAnalysis struct {
	ReasonCategory    *string  `json:"reasonCategory" example:"technical_problem"`
	ReasonProbability *float64 `json:"reasonProbability" example:"0.93"`
	AbuseProbability  *float64 `json:"abuseProbability" example:"0.35"`
	Outcome           *string  `json:"outcome" enums:"auto,escalated" example:"escalated"`
} // @name RefundAnalysis

type RefundCustomer struct {
	DownloadCount   int        `json:"downloadCount" example:"1"`
	PaidAt          *time.Time `json:"paidAt" example:"2026-11-01T12:00:00Z"`
	PendingRefunds  int64      `json:"pendingRefunds" example:"1"`
	ApprovedRefunds int64      `json:"approvedRefunds" example:"2"`
	RejectedRefunds int64      `json:"rejectedRefunds" example:"0"`
	FailedRefunds   int64      `json:"failedRefunds" example:"0"`
} // @name RefundCustomer

type RefundListResponse struct {
	Items  []RefundResponse `json:"items"`
	Total  int64            `json:"total" example:"42"`
	Limit  int              `json:"limit" example:"20"`
	Offset int              `json:"offset" example:"0"`
} // @name RefundListResponse
