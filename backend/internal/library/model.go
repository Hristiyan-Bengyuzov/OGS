package library

import (
	"time"

	"ogs/internal/game"
	"ogs/internal/order"
	"ogs/internal/user"
)

type LibraryEntry struct {
	ID            uint            `gorm:"primaryKey" json:"id"`
	UserID        uint            `gorm:"not null;uniqueIndex:idx_library_user_game" json:"userId"`
	User          user.User       `gorm:"foreignKey:UserID;constraint:OnDelete:RESTRICT" json:"-"`
	GameID        uint            `gorm:"not null;uniqueIndex:idx_library_user_game" json:"gameId"`
	Game          game.Game       `gorm:"foreignKey:GameID;constraint:OnDelete:RESTRICT" json:"game"`
	OrderItemID   uint            `gorm:"not null;uniqueIndex" json:"orderItemId"`
	OrderItem     order.OrderItem `gorm:"foreignKey:OrderItemID;constraint:OnDelete:RESTRICT" json:"-"`
	DownloadCount int             `gorm:"not null;default:0" json:"downloadCount"`
	RevokedAt     *time.Time      `json:"revokedAt"`
	CreatedAt     time.Time       `json:"createdAt"`
	UpdatedAt     time.Time       `json:"updatedAt"`
}

func (LibraryEntry) TableName() string {
	return "library_entries"
}
