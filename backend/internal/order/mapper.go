package order

import (
	"ogs/internal/order/dto"
	"ogs/internal/platform/crud"
)

func toResponse(o *Order, receiptIDs []uint) dto.OrderResponse {
	items := make([]dto.OrderItemResponse, len(o.Items))
	for i, item := range o.Items {
		items[i] = dto.OrderItemResponse{
			ID:        item.ID,
			GameID:    item.GameID,
			GameTitle: item.Game.Title,
			Price:     item.Price,
		}
	}
	if receiptIDs == nil {
		receiptIDs = []uint{}
	}
	return dto.OrderResponse{
		ID:          o.ID,
		UserID:      o.UserID,
		Status:      string(o.Status),
		TotalAmount: o.TotalAmount,
		Currency:    o.Currency,
		PaidAt:      o.PaidAt,
		Items:       items,
		ReceiptIDs:  receiptIDs,
		CreatedAt:   o.CreatedAt,
		UpdatedAt:   o.UpdatedAt,
	}
}

func toListResponse(page crud.Page[Order], receipts map[uint][]uint, opts crud.ListOptions) dto.OrderListResponse {
	items := make([]dto.OrderResponse, len(page.Items))
	for i := range page.Items {
		items[i] = toResponse(&page.Items[i], receipts[page.Items[i].ID])
	}
	return dto.OrderListResponse{
		Items:  items,
		Total:  page.Total,
		Limit:  opts.Limit,
		Offset: opts.Offset,
	}
}

func toCheckoutResponse(c *Checkout) dto.CheckoutResponse {
	return dto.CheckoutResponse{
		Order:       toResponse(c.Order, c.ReceiptIDs),
		CheckoutURL: c.URL,
	}
}
