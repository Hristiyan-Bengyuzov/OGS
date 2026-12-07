package repository

import (
	"context"
	"fmt"

	"ogs/internal/ai"
	"ogs/internal/dashboard"
	"ogs/internal/refund"
	"ogs/internal/review"

	"gorm.io/gorm"
)

var _ dashboard.Repository = (*Postgres)(nil)

type Postgres struct {
	db *gorm.DB
}

func NewPostgres(db *gorm.DB) *Postgres {
	return &Postgres{db: db}
}

func (r *Postgres) Stats(ctx context.Context) (dashboard.Stats, error) {
	var s dashboard.Stats
	err := r.db.WithContext(ctx).Model(&review.Review{}).Select(`
count(*) FILTER (WHERE ai_outcome IS NOT NULL) AS checked,
count(*) FILTER (WHERE ai_outcome = @auto) AS automatic,
count(*) FILTER (WHERE ai_outcome = @auto AND decision_source = @admin
	AND status <> CASE WHEN ai_abuse_probability >= @hide THEN @hidden ELSE @published END) AS changed,
count(*) FILTER (WHERE status = @flagged) AS awaiting_moderation`,
		map[string]any{
			"auto":      ai.OutcomeAuto,
			"admin":     ai.SourceAdmin,
			"hide":      review.HideThreshold,
			"hidden":    review.StatusHidden,
			"published": review.StatusPublished,
			"flagged":   review.StatusFlagged,
		}).Scan(&s.Reviews).Error
	if err != nil {
		return dashboard.Stats{}, fmt.Errorf("count review decisions: %w", err)
	}
	err = r.db.WithContext(ctx).Model(&refund.RefundRequest{}).Select(`
count(*) AS requests,
count(*) FILTER (WHERE decision_source IN @automatic) AS automatic,
count(*) FILTER (WHERE status = @pending) AS pending`,
		map[string]any{
			"automatic": []ai.DecisionSource{ai.SourcePolicy, ai.SourceAI},
			"pending":   refund.StatusPending,
		}).Scan(&s.Refunds).Error
	if err != nil {
		return dashboard.Stats{}, fmt.Errorf("count refund decisions: %w", err)
	}
	return s, nil
}
