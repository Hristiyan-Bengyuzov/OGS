package repository

import (
	"context"
	"errors"
	"fmt"

	"ogs/internal/platform/crud"
	"ogs/internal/receipt"

	"gorm.io/gorm"
)

var _ receipt.Repository = (*Postgres)(nil)

type Postgres struct {
	*crud.GormRepository[receipt.Receipt]
	db *gorm.DB
}

func NewPostgres(db *gorm.DB) *Postgres {
	return &Postgres{
		GormRepository: crud.NewGormRepository[receipt.Receipt](db, crud.GormConfig{
			Sortable: map[string]string{
				"id":       "id",
				"number":   "number",
				"issuedAt": "issued_at",
				"total":    "total",
			},
			DefaultSort: "issuedAt",
			NotFound:    receipt.ErrNotFound,
		}),
		db: db,
	}
}

func (r *Postgres) ListFiltered(ctx context.Context, filter receipt.Filter, opts crud.ListOptions) (crud.Page[receipt.Receipt], error) {
	page, err := r.GormRepository.ListFiltered(ctx, opts, func(tx *gorm.DB) *gorm.DB {
		if filter.UserID != nil {
			tx = tx.Where("user_id = ?", *filter.UserID)
		}
		if filter.OrderID != nil {
			tx = tx.Where("order_id = ?", *filter.OrderID)
		}
		if filter.Kind != "" {
			tx = tx.Where("kind = ?", filter.Kind)
		}
		if filter.IssuedFrom != nil {
			tx = tx.Where("issued_at >= ?", *filter.IssuedFrom)
		}
		if filter.IssuedBefore != nil {
			tx = tx.Where("issued_at < ?", *filter.IssuedBefore)
		}
		return tx
	})
	if err != nil {
		return crud.Page[receipt.Receipt]{}, err
	}
	if err := loadItems(r.db.WithContext(ctx), page.Items); err != nil {
		return crud.Page[receipt.Receipt]{}, err
	}
	return page, nil
}

func (r *Postgres) GetByID(ctx context.Context, id uint) (*receipt.Receipt, error) {
	var rc receipt.Receipt
	err := r.db.WithContext(ctx).Preload("Items", sortedByID).First(&rc, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, receipt.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get receipt %d: %w", id, err)
	}
	return &rc, nil
}

func loadItems(tx *gorm.DB, receipts []receipt.Receipt) error {
	if len(receipts) == 0 {
		return nil
	}
	ids := make([]uint, len(receipts))
	byID := make(map[uint]*receipt.Receipt, len(receipts))
	for i := range receipts {
		ids[i] = receipts[i].ID
		receipts[i].Items = []receipt.ReceiptItem{}
		byID[receipts[i].ID] = &receipts[i]
	}
	var items []receipt.ReceiptItem
	if err := tx.Where("receipt_id IN ?", ids).Order("id").Find(&items).Error; err != nil {
		return fmt.Errorf("load receipt items: %w", err)
	}
	for _, item := range items {
		rc := byID[item.ReceiptID]
		rc.Items = append(rc.Items, item)
	}
	return nil
}

func sortedByID(tx *gorm.DB) *gorm.DB {
	return tx.Order("id")
}
