package order

import (
	"time"

	"ogs/internal/game"
	"ogs/internal/user"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusPaid      Status = "paid"
	StatusCancelled Status = "cancelled"
)

type Order struct {
	ID                    uint        `gorm:"primaryKey" json:"id"`
	UserID                uint        `gorm:"not null;index" json:"userId"`
	User                  user.User   `gorm:"foreignKey:UserID;constraint:OnDelete:RESTRICT" json:"-"`
	Status                Status      `gorm:"type:varchar(20);not null;default:pending;index" json:"status"`
	TotalAmount           int64       `gorm:"not null" json:"totalAmount"`
	Currency              string      `gorm:"size:3;not null;default:USD" json:"currency"`
	StripeSessionID       *string     `gorm:"size:255;uniqueIndex" json:"-"`
	StripePaymentIntentID *string     `gorm:"size:255;index" json:"-"`
	PaidAt                *time.Time  `json:"paidAt"`
	Items                 []OrderItem `gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE" json:"items"`
	CreatedAt             time.Time   `json:"createdAt"`
	UpdatedAt             time.Time   `json:"updatedAt"`
}

type OrderItem struct {
	ID      uint      `gorm:"primaryKey" json:"id"`
	OrderID uint      `gorm:"not null;uniqueIndex:idx_order_items_order_game" json:"orderId"`
	GameID  uint      `gorm:"not null;uniqueIndex:idx_order_items_order_game;index" json:"gameId"`
	Game    game.Game `gorm:"foreignKey:GameID;constraint:OnDelete:RESTRICT" json:"game"`
	Price   int64     `gorm:"not null" json:"price"`
}
