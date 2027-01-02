package refund

import (
	"time"

	"ogs/internal/ai"
	"ogs/internal/order"
	"ogs/internal/user"
)

type Status string

const (
	StatusPending  Status = "pending"
	StatusApproved Status = "approved"
	StatusRejected Status = "rejected"
	StatusFailed   Status = "failed"
)

type Reason string

const (
	ReasonTechnicalProblem   Reason = "technical_problem"
	ReasonNotAsDescribed     Reason = "not_as_described"
	ReasonAccidentalPurchase Reason = "accidental_purchase"
	ReasonOther              Reason = "other"
)

type RefundRequest struct {
	ID             uint               `gorm:"primaryKey" json:"id"`
	UserID         uint               `gorm:"not null;index" json:"userId"`
	User           user.User          `gorm:"foreignKey:UserID;constraint:OnDelete:RESTRICT" json:"-"`
	OrderItemID    uint               `gorm:"not null;uniqueIndex" json:"orderItemId"`
	OrderItem      order.OrderItem    `gorm:"foreignKey:OrderItemID;constraint:OnDelete:RESTRICT" json:"orderItem"`
	Reason         Reason             `gorm:"type:varchar(30);not null" json:"reason"`
	Description    string             `gorm:"type:text" json:"description"`
	Status         Status             `gorm:"type:varchar(20);not null;default:pending;index" json:"status"`
	Analysis       ai.RefundAnalysis  `gorm:"embedded;embeddedPrefix:ai_" json:"analysis"`
	DecisionSource *ai.DecisionSource `gorm:"type:varchar(20)" json:"decisionSource"`
	DecidedByID    *uint              `json:"decidedById"`
	DecidedBy      *user.User         `gorm:"foreignKey:DecidedByID;constraint:OnDelete:SET NULL" json:"-"`
	DecidedAt      *time.Time         `json:"decidedAt"`
	StripeRefundID *string            `gorm:"size:255" json:"-"`
	CreatedAt      time.Time          `json:"createdAt"`
	UpdatedAt      time.Time          `json:"updatedAt"`
}
