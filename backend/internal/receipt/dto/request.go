package dto

type ReceiptFilter struct {
	UserID  *uint  `query:"userId" validate:"omitempty,min=1"`
	OrderID *uint  `query:"orderId" validate:"omitempty,min=1"`
	Kind    string `query:"kind" validate:"omitempty,oneof=purchase refund"`
	From    string `query:"from" validate:"omitempty,datetime=2006-01-02"`
	To      string `query:"to" validate:"omitempty,datetime=2006-01-02"`
}
