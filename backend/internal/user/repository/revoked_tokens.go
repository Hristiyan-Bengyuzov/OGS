package repository

import (
	"context"
	"fmt"
	"time"

	"ogs/internal/platform/auth"
	"ogs/internal/user"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var _ auth.Revocations = (*RevokedTokens)(nil)

type RevokedTokens struct {
	db *gorm.DB
}

func NewRevokedTokens(db *gorm.DB) *RevokedTokens {
	return &RevokedTokens{db: db}
}

func (r *RevokedTokens) Revoke(ctx context.Context, tokenID string, expiresAt time.Time) error {
	db := r.db.WithContext(ctx)
	if err := db.Where("expires_at < ?", time.Now()).Delete(&user.RevokedToken{}).Error; err != nil {
		return fmt.Errorf("delete expired revoked tokens: %w", err)
	}
	token := user.RevokedToken{ID: tokenID, ExpiresAt: expiresAt}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&token).Error; err != nil {
		return fmt.Errorf("revoke token: %w", err)
	}
	return nil
}

func (r *RevokedTokens) IsRevoked(ctx context.Context, tokenID string) (bool, error) {
	var n int64
	if err := r.db.WithContext(ctx).Model(&user.RevokedToken{}).Where("id = ?", tokenID).Count(&n).Error; err != nil {
		return false, fmt.Errorf("check revoked token: %w", err)
	}
	return n > 0, nil
}
