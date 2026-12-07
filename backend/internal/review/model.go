package review

import (
	"time"

	"ogs/internal/ai"
	"ogs/internal/game"
	"ogs/internal/user"
)

type Status string

const (
	StatusPublished Status = "published"
	StatusFlagged   Status = "flagged"
	StatusHidden    Status = "hidden"
)

type Review struct {
	ID             uint              `gorm:"primaryKey" json:"id"`
	UserID         uint              `gorm:"not null;uniqueIndex:idx_reviews_user_game" json:"userId"`
	User           user.User         `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"user"`
	GameID         uint              `gorm:"not null;uniqueIndex:idx_reviews_user_game;index" json:"gameId"`
	Game           game.Game         `gorm:"foreignKey:GameID;constraint:OnDelete:CASCADE" json:"-"`
	Rating         int               `gorm:"not null;check:rating BETWEEN 1 AND 5" json:"rating"`
	Text           string            `gorm:"type:text;not null" json:"text"`
	Status         Status            `gorm:"type:varchar(20);not null;index" json:"status"`
	Analysis       ai.ReviewAnalysis `gorm:"embedded;embeddedPrefix:ai_" json:"analysis"`
	DecisionSource ai.DecisionSource `gorm:"type:varchar(20);not null" json:"decisionSource"`
	ModeratedByID  *uint             `json:"moderatedById"`
	ModeratedBy    *user.User        `gorm:"foreignKey:ModeratedByID;constraint:OnDelete:SET NULL" json:"-"`
	ModeratedAt    *time.Time        `json:"moderatedAt"`
	CreatedAt      time.Time         `json:"createdAt"`
	UpdatedAt      time.Time         `json:"updatedAt"`
}
