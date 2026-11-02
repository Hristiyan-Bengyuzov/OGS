package receipt

import (
	"time"

	"ogs/internal/order"
	"ogs/internal/refund"
	"ogs/internal/user"
)

type Kind string

const (
	KindPurchase Kind = "purchase"
	KindRefund   Kind = "refund"
)

type Receipt struct {
	ID              uint                  `gorm:"primaryKey" json:"id"`
	Number          string                `gorm:"size:30;not null;uniqueIndex" json:"number"`
	Kind            Kind                  `gorm:"type:varchar(20);not null" json:"kind"`
	OrderID         uint                  `gorm:"not null;index;uniqueIndex:idx_receipts_purchase_order,where:kind = 'purchase'" json:"orderId"`
	Order           order.Order           `gorm:"foreignKey:OrderID;constraint:OnDelete:RESTRICT" json:"-"`
	RefundRequestID *uint                 `gorm:"uniqueIndex;check:(kind = 'purchase' AND refund_request_id IS NULL) OR (kind = 'refund' AND refund_request_id IS NOT NULL)" json:"refundRequestId"`
	RefundRequest   *refund.RefundRequest `gorm:"foreignKey:RefundRequestID;constraint:OnDelete:RESTRICT" json:"-"`
	UserID          uint                  `gorm:"not null;index" json:"userId"`
	User            user.User             `gorm:"foreignKey:UserID;constraint:OnDelete:RESTRICT" json:"-"`

	BillingName    string  `gorm:"size:200;not null" json:"billingName"`
	BillingEmail   string  `gorm:"size:255;not null" json:"billingEmail"`
	BillingCountry *string `gorm:"size:2" json:"billingCountry"`

	Currency  string `gorm:"size:3;not null" json:"currency"`
	Subtotal  int64  `gorm:"not null;check:subtotal >= 0" json:"subtotal"`
	TaxRate   int    `gorm:"not null;check:tax_rate BETWEEN 0 AND 10000" json:"taxRate"`
	TaxAmount int64  `gorm:"not null;check:tax_amount >= 0" json:"taxAmount"`
	Total     int64  `gorm:"not null;check:total = subtotal + tax_amount" json:"total"`

	PaymentMethod string  `gorm:"size:30;not null" json:"paymentMethod"`
	CardBrand     *string `gorm:"size:20" json:"cardBrand"`
	CardLast4     *string `gorm:"size:4" json:"cardLast4"`

	Items    []ReceiptItem `gorm:"foreignKey:ReceiptID;constraint:OnDelete:CASCADE" json:"items"`
	IssuedAt time.Time     `gorm:"not null;autoCreateTime;index" json:"issuedAt"`
}

type ReceiptItem struct {
	ID            uint            `gorm:"primaryKey" json:"id"`
	ReceiptID     uint            `gorm:"not null;uniqueIndex:idx_receipt_items_receipt_order_item" json:"receiptId"`
	OrderItemID   uint            `gorm:"not null;uniqueIndex:idx_receipt_items_receipt_order_item;index" json:"orderItemId"`
	OrderItem     order.OrderItem `gorm:"foreignKey:OrderItemID;constraint:OnDelete:RESTRICT" json:"-"`
	GameTitle     string          `gorm:"size:200;not null" json:"gameTitle"`
	PublisherName string          `gorm:"size:150;not null" json:"publisherName"`
	Amount        int64           `gorm:"not null;check:amount >= 0" json:"amount"`
}
