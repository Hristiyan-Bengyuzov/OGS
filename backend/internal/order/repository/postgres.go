package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"ogs/internal/game"
	"ogs/internal/library"
	"ogs/internal/order"
	"ogs/internal/platform/crud"
	"ogs/internal/receipt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var _ order.Repository = (*Postgres)(nil)

const upsertLibraryEntry = `INSERT INTO library_entries (user_id, game_id, order_item_id, download_count, created_at, updated_at)
VALUES (?, ?, ?, 0, now(), now())
ON CONFLICT (user_id, game_id) DO UPDATE
SET order_item_id = EXCLUDED.order_item_id, revoked_at = NULL, download_count = 0, updated_at = now()
WHERE library_entries.revoked_at IS NOT NULL`

type Postgres struct {
	*crud.GormRepository[order.Order]
	db *gorm.DB
}

func NewPostgres(db *gorm.DB) *Postgres {
	return &Postgres{
		GormRepository: crud.NewGormRepository[order.Order](db, crud.GormConfig{
			Sortable: map[string]string{
				"id":          "id",
				"status":      "status",
				"totalAmount": "total_amount",
				"createdAt":   "created_at",
				"paidAt":      "paid_at",
			},
			DefaultSort: "createdAt",
			NotFound:    order.ErrNotFound,
		}),
		db: db,
	}
}

func (r *Postgres) ListFiltered(ctx context.Context, filter order.Filter, opts crud.ListOptions) (crud.Page[order.Order], error) {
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
		return crud.Page[order.Order]{}, err
	}
	if err := loadItems(r.db.WithContext(ctx), page.Items); err != nil {
		return crud.Page[order.Order]{}, err
	}
	return page, nil
}

func (r *Postgres) GetByID(ctx context.Context, id uint) (*order.Order, error) {
	return get(r.db.WithContext(ctx), id)
}

func (r *Postgres) ReceiptIDs(ctx context.Context, orderIDs []uint) (map[uint][]uint, error) {
	ids := make(map[uint][]uint, len(orderIDs))
	if len(orderIDs) == 0 {
		return ids, nil
	}
	var rows []receipt.Receipt
	err := r.db.WithContext(ctx).Select("id", "order_id").
		Where("order_id IN ?", orderIDs).Order("id").Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list receipt ids: %w", err)
	}
	for _, row := range rows {
		ids[row.OrderID] = append(ids[row.OrderID], row.ID)
	}
	return ids, nil
}

func (r *Postgres) FindGames(ctx context.Context, ids []uint) ([]game.Game, error) {
	var games []game.Game
	if err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&games).Error; err != nil {
		return nil, fmt.Errorf("find games: %w", err)
	}
	return games, nil
}

func (r *Postgres) OwnedGameIDs(ctx context.Context, userID uint, gameIDs []uint) ([]uint, error) {
	var ids []uint
	err := r.db.WithContext(ctx).Model(&library.LibraryEntry{}).
		Where("user_id = ? AND game_id IN ? AND revoked_at IS NULL", userID, gameIDs).
		Pluck("game_id", &ids).Error
	if err != nil {
		return nil, fmt.Errorf("find owned games: %w", err)
	}
	return ids, nil
}

func (r *Postgres) Create(ctx context.Context, o *order.Order) error {
	if err := r.db.WithContext(ctx).Omit("User", "Items.Game").Create(o).Error; err != nil {
		return fmt.Errorf("create order: %w", err)
	}
	return nil
}

func (r *Postgres) SetSession(ctx context.Context, orderID uint, sessionID string) error {
	err := r.db.WithContext(ctx).Model(&order.Order{}).Where("id = ?", orderID).
		Update("stripe_session_id", sessionID).Error
	if err != nil {
		return fmt.Errorf("set checkout session of order %d: %w", orderID, err)
	}
	return nil
}

func (r *Postgres) FindBySession(ctx context.Context, sessionID string) (*order.Order, error) {
	var o order.Order
	err := r.db.WithContext(ctx).Preload("User", unscoped).
		Where("stripe_session_id = ?", sessionID).First(&o).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, order.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find order by checkout session: %w", err)
	}
	return &o, nil
}

func (r *Postgres) PendingWithGames(ctx context.Context, userID uint, gameIDs []uint) ([]order.Order, error) {
	withGames := r.db.Model(&order.OrderItem{}).Select("order_id").Where("game_id IN ?", gameIDs)
	var orders []order.Order
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND status = ? AND id IN (?)", userID, order.StatusPending, withGames).
		Order("id").Find(&orders).Error
	if err != nil {
		return nil, fmt.Errorf("find pending orders with games: %w", err)
	}
	return orders, nil
}

func (r *Postgres) Cancel(ctx context.Context, orderID uint) error {
	err := r.db.WithContext(ctx).Model(&order.Order{}).
		Where("id = ? AND status = ?", orderID, order.StatusPending).
		Update("status", order.StatusCancelled).Error
	if err != nil {
		return fmt.Errorf("cancel order %d: %w", orderID, err)
	}
	return nil
}

func (r *Postgres) Fulfil(ctx context.Context, orderID uint, p order.Purchase) (*order.Order, error) {
	var fulfilled *order.Order
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var o order.Order
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&o, orderID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return order.ErrNotFound
		}
		if err != nil {
			return err
		}
		if o.Status != order.StatusPaid {
			if err := fulfil(ctx, tx, &o, p); err != nil {
				return err
			}
		}
		fulfilled, err = get(tx, orderID)
		return err
	})
	if errors.Is(err, order.ErrNotFound) {
		return nil, err
	}
	if err != nil {
		return nil, fmt.Errorf("fulfil order %d: %w", orderID, err)
	}
	return fulfilled, nil
}

func fulfil(ctx context.Context, tx *gorm.DB, o *order.Order, p order.Purchase) error {
	now := time.Now()
	err := tx.Model(o).Updates(map[string]any{
		"status":                   order.StatusPaid,
		"paid_at":                  now,
		"stripe_payment_intent_id": p.PaymentIntentID,
	}).Error
	if err != nil {
		return err
	}

	var items []order.OrderItem
	err = tx.Where("order_id = ?", o.ID).Order("id").
		Preload("Game", unscoped).Preload("Game.Publisher", unscoped).Find(&items).Error
	if err != nil {
		return err
	}

	for _, item := range items {
		res := tx.Exec(upsertLibraryEntry, o.UserID, item.GameID, item.ID)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			slog.WarnContext(ctx, "paid order contains a game the customer already owns", "order", o.ID, "game", item.GameID)
		}
	}

	var number int64
	if err := tx.Raw("SELECT nextval('receipt_number_seq')").Scan(&number).Error; err != nil {
		return err
	}
	rc := receipt.Receipt{
		Number:         fmt.Sprintf("OGS-%06d", number),
		Kind:           receipt.KindPurchase,
		OrderID:        o.ID,
		UserID:         o.UserID,
		BillingName:    p.BillingName,
		BillingEmail:   p.BillingEmail,
		BillingCountry: p.BillingCountry,
		Currency:       o.Currency,
		Subtotal:       p.Subtotal,
		TaxRate:        p.TaxRate,
		TaxAmount:      p.TaxAmount,
		Total:          o.TotalAmount,
		PaymentMethod:  p.PaymentMethod,
		CardBrand:      p.CardBrand,
		CardLast4:      p.CardLast4,
	}
	for _, item := range items {
		rc.Items = append(rc.Items, receipt.ReceiptItem{
			OrderItemID:   item.ID,
			GameTitle:     item.Game.Title,
			PublisherName: item.Game.Publisher.Name,
			Amount:        item.Price,
		})
	}
	return tx.Omit("Order", "User", "RefundRequest", "Items.OrderItem").Create(&rc).Error
}

func get(tx *gorm.DB, id uint) (*order.Order, error) {
	var o order.Order
	err := tx.Preload("Items", sortedByID).Preload("Items.Game", unscoped).First(&o, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, order.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get order %d: %w", id, err)
	}
	return &o, nil
}

func loadItems(tx *gorm.DB, orders []order.Order) error {
	if len(orders) == 0 {
		return nil
	}
	ids := make([]uint, len(orders))
	byID := make(map[uint]*order.Order, len(orders))
	for i := range orders {
		ids[i] = orders[i].ID
		orders[i].Items = []order.OrderItem{}
		byID[orders[i].ID] = &orders[i]
	}
	var items []order.OrderItem
	err := tx.Where("order_id IN ?", ids).Order("id").Preload("Game", unscoped).Find(&items).Error
	if err != nil {
		return fmt.Errorf("load order items: %w", err)
	}
	for _, item := range items {
		o := byID[item.OrderID]
		o.Items = append(o.Items, item)
	}
	return nil
}

func unscoped(tx *gorm.DB) *gorm.DB {
	return tx.Unscoped()
}

func sortedByID(tx *gorm.DB) *gorm.DB {
	return tx.Order("id")
}
