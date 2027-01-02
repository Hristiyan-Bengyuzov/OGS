package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"ogs/internal/ai"
	"ogs/internal/library"
	"ogs/internal/order"
	"ogs/internal/platform/apperr"
	"ogs/internal/platform/crud"
	"ogs/internal/receipt"
	"ogs/internal/refund"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var _ refund.Repository = (*Postgres)(nil)

const otherPurchase = `SELECT oi.id FROM order_items oi
JOIN orders o ON o.id = oi.order_id
WHERE o.user_id = ? AND o.status = ? AND oi.game_id = ? AND oi.id <> ?
AND NOT EXISTS (SELECT 1 FROM refund_requests rr WHERE rr.order_item_id = oi.id AND rr.status IN ?)
ORDER BY oi.id DESC LIMIT 1`

type Postgres struct {
	*crud.GormRepository[refund.RefundRequest]
	db *gorm.DB
}

func NewPostgres(db *gorm.DB) *Postgres {
	return &Postgres{
		GormRepository: crud.NewGormRepository[refund.RefundRequest](db, crud.GormConfig{
			Sortable: map[string]string{
				"id":        "id",
				"status":    "status",
				"createdAt": "created_at",
				"decidedAt": "decided_at",
			},
			DefaultSort: "createdAt",
			NotFound:    refund.ErrNotFound,
			Duplicate:   refund.ErrAlreadyRequested,
		}),
		db: db,
	}
}

func (r *Postgres) ListFiltered(ctx context.Context, filter refund.Filter, opts crud.ListOptions) (crud.Page[refund.RefundRequest], error) {
	page, err := r.GormRepository.ListFiltered(ctx, opts, func(tx *gorm.DB) *gorm.DB {
		if filter.UserID != nil {
			tx = tx.Where("user_id = ?", *filter.UserID)
		}
		if filter.Status != "" {
			tx = tx.Where("status = ?", filter.Status)
		}
		return tx
	})
	if err != nil {
		return crud.Page[refund.RefundRequest]{}, err
	}
	if err := r.loadItems(ctx, page.Items); err != nil {
		return crud.Page[refund.RefundRequest]{}, err
	}
	return page, nil
}

func (r *Postgres) GetByID(ctx context.Context, id uint) (*refund.RefundRequest, error) {
	var rr refund.RefundRequest
	err := r.db.WithContext(ctx).Preload("OrderItem").Preload("OrderItem.Game", unscoped).First(&rr, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, refund.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get refund request %d: %w", id, err)
	}
	return &rr, nil
}

func (r *Postgres) Orders(ctx context.Context, ids []uint) (map[uint]order.Order, error) {
	orders := make(map[uint]order.Order, len(ids))
	if len(ids) == 0 {
		return orders, nil
	}
	var rows []order.Order
	if err := r.db.WithContext(ctx).Find(&rows, ids).Error; err != nil {
		return nil, fmt.Errorf("load refunded orders: %w", err)
	}
	for _, o := range rows {
		orders[o.ID] = o
	}
	return orders, nil
}

func (r *Postgres) FindItem(ctx context.Context, userID, orderItemID uint) (*order.OrderItem, error) {
	ownOrders := r.db.Model(&order.Order{}).Select("id").Where("user_id = ?", userID)
	var item order.OrderItem
	err := r.db.WithContext(ctx).Preload("Game", unscoped).
		Where("id = ? AND order_id IN (?)", orderItemID, ownOrders).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, refund.ErrUnknownItem
	}
	if err != nil {
		return nil, fmt.Errorf("find order item %d: %w", orderItemID, err)
	}
	return &item, nil
}

func (r *Postgres) IsRequested(ctx context.Context, orderItemID uint) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&refund.RefundRequest{}).Where("order_item_id = ?", orderItemID).Count(&n).Error
	if err != nil {
		return false, fmt.Errorf("check refund requests of order item %d: %w", orderItemID, err)
	}
	return n > 0, nil
}

func (r *Postgres) DownloadCount(ctx context.Context, userID, gameID uint) (int, error) {
	var e library.LibraryEntry
	err := r.db.WithContext(ctx).Where("user_id = ? AND game_id = ?", userID, gameID).First(&e).Error
	if err != nil {
		return 0, fmt.Errorf("get downloads of game %d by user %d: %w", gameID, userID, err)
	}
	return e.DownloadCount, nil
}

func (r *Postgres) History(ctx context.Context, userID uint) (refund.History, error) {
	var h refund.History
	err := r.db.WithContext(ctx).Model(&refund.RefundRequest{}).Where("user_id = ?", userID).
		Select("count(*) FILTER (WHERE status = ?) AS pending, count(*) FILTER (WHERE status = ?) AS approved, count(*) FILTER (WHERE status = ?) AS rejected, count(*) FILTER (WHERE status = ?) AS failed",
			refund.StatusPending, refund.StatusApproved, refund.StatusRejected, refund.StatusFailed).
		Scan(&h).Error
	if err != nil {
		return refund.History{}, fmt.Errorf("get refund history of user %d: %w", userID, err)
	}
	return h, nil
}

func (r *Postgres) Approve(ctx context.Context, id uint, a refund.Approval, pay func(ctx context.Context) (string, error)) error {
	var refundID string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		rr, err := lockPending(tx, id)
		if err != nil {
			return err
		}
		var item order.OrderItem
		if err := tx.First(&item, rr.OrderItemID).Error; err != nil {
			return err
		}
		if err := takeBack(tx, rr.UserID, item, a.NeverDownloaded); err != nil {
			return err
		}
		changes := decision(refund.StatusApproved, a.Source, a.AdministratorID)
		if a.Source == ai.SourceAI {
			changes["ai_outcome"] = ai.OutcomeAuto
		}
		if err := tx.Model(rr).Updates(changes).Error; err != nil {
			return err
		}
		if err := issueReceipt(tx, rr, item); err != nil {
			return err
		}

		refundID, err = pay(ctx)
		if err != nil {
			return err
		}
		return tx.Model(rr).Update("stripe_refund_id", refundID).Error
	})
	if err == nil {
		return nil
	}
	if refundID != "" {
		slog.ErrorContext(ctx, "money was returned but the refund was not saved, approve the request again",
			"request", id, "stripeRefund", refundID, "error", err)
	}
	var appErr *apperr.Error
	if errors.As(err, &appErr) || errors.Is(err, refund.ErrDownloaded) {
		return err
	}
	return fmt.Errorf("approve refund request %d: %w", id, err)
}

func (r *Postgres) Reject(ctx context.Context, id, administratorID uint) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		rr, err := lockPending(tx, id)
		if err != nil {
			return err
		}
		return tx.Model(rr).Updates(decision(refund.StatusRejected, ai.SourceAdmin, &administratorID)).Error
	})
	var appErr *apperr.Error
	if err == nil || errors.As(err, &appErr) {
		return err
	}
	return fmt.Errorf("reject refund request %d: %w", id, err)
}

func (r *Postgres) MarkFailed(ctx context.Context, id uint, stripeRefundID string) (bool, error) {
	changed := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rr refund.RefundRequest
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&rr).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return refund.ErrNotFound
		}
		if err != nil {
			return err
		}
		if rr.StripeRefundID == nil || *rr.StripeRefundID != stripeRefundID {
			return refund.ErrNotFound
		}
		if rr.Status != refund.StatusApproved {
			return nil
		}
		changed = true
		return tx.Model(&rr).Update("status", refund.StatusFailed).Error
	})
	if errors.Is(err, refund.ErrNotFound) {
		return false, err
	}
	if err != nil {
		return false, fmt.Errorf("mark refund request %d as failed: %w", id, err)
	}
	return changed, nil
}

func (r *Postgres) loadItems(ctx context.Context, requests []refund.RefundRequest) error {
	if len(requests) == 0 {
		return nil
	}
	ids := make([]uint, len(requests))
	for i := range requests {
		ids[i] = requests[i].OrderItemID
	}
	var items []order.OrderItem
	if err := r.db.WithContext(ctx).Preload("Game", unscoped).Find(&items, ids).Error; err != nil {
		return fmt.Errorf("load refunded items: %w", err)
	}
	byID := make(map[uint]order.OrderItem, len(items))
	for _, item := range items {
		byID[item.ID] = item
	}
	for i := range requests {
		requests[i].OrderItem = byID[requests[i].OrderItemID]
	}
	return nil
}

func lockPending(tx *gorm.DB, id uint) (*refund.RefundRequest, error) {
	var rr refund.RefundRequest
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&rr, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, refund.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if rr.Status != refund.StatusPending {
		return nil, refund.ErrAlreadyDecided
	}
	return &rr, nil
}

func takeBack(tx *gorm.DB, userID uint, item order.OrderItem, neverDownloaded bool) error {
	var e library.LibraryEntry
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("user_id = ? AND game_id = ?", userID, item.GameID).First(&e).Error
	if err != nil {
		return err
	}
	if neverDownloaded && e.DownloadCount > 0 {
		return refund.ErrDownloaded
	}
	if e.OrderItemID != item.ID {
		return nil
	}

	var other []uint
	takenBack := []refund.Status{refund.StatusApproved, refund.StatusFailed}
	err = tx.Raw(otherPurchase, userID, order.StatusPaid, item.GameID, item.ID, takenBack).Scan(&other).Error
	if err != nil {
		return err
	}
	if len(other) > 0 {
		return tx.Model(&e).Update("order_item_id", other[0]).Error
	}
	return tx.Model(&e).Update("revoked_at", time.Now()).Error
}

func issueReceipt(tx *gorm.DB, rr *refund.RefundRequest, item order.OrderItem) error {
	var purchase receipt.Receipt
	err := tx.Preload("Items", "order_item_id = ?", item.ID).
		Where("order_id = ? AND kind = ?", item.OrderID, receipt.KindPurchase).First(&purchase).Error
	if err != nil {
		return err
	}
	if len(purchase.Items) != 1 {
		return fmt.Errorf("order item %d is not on receipt %s", item.ID, purchase.Number)
	}
	var number int64
	if err := tx.Raw("SELECT nextval('receipt_number_seq')").Scan(&number).Error; err != nil {
		return err
	}
	line := purchase.Items[0]
	subtotal, tax := order.SplitVAT(line.Amount, purchase.TaxRate)
	rc := receipt.Receipt{
		Number:          fmt.Sprintf("OGS-%06d", number),
		Kind:            receipt.KindRefund,
		OrderID:         purchase.OrderID,
		RefundRequestID: &rr.ID,
		UserID:          purchase.UserID,
		BillingName:     purchase.BillingName,
		BillingEmail:    purchase.BillingEmail,
		BillingCountry:  purchase.BillingCountry,
		Currency:        purchase.Currency,
		Subtotal:        subtotal,
		TaxRate:         purchase.TaxRate,
		TaxAmount:       tax,
		Total:           line.Amount,
		PaymentMethod:   purchase.PaymentMethod,
		CardBrand:       purchase.CardBrand,
		CardLast4:       purchase.CardLast4,
		Items: []receipt.ReceiptItem{{
			OrderItemID:   item.ID,
			GameTitle:     line.GameTitle,
			PublisherName: line.PublisherName,
			Amount:        line.Amount,
		}},
	}
	return tx.Omit("Order", "User", "RefundRequest", "Items.OrderItem").Create(&rc).Error
}

func decision(status refund.Status, source ai.DecisionSource, administratorID *uint) map[string]any {
	return map[string]any{
		"status":          status,
		"decision_source": source,
		"decided_by_id":   administratorID,
		"decided_at":      time.Now(),
	}
}

func unscoped(tx *gorm.DB) *gorm.DB {
	return tx.Unscoped()
}
