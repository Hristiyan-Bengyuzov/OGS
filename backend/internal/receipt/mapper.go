package receipt

import (
	"ogs/internal/platform/crud"
	"ogs/internal/receipt/dto"
)

func toResponse(rc *Receipt) dto.ReceiptResponse {
	items := make([]dto.ReceiptItemResponse, len(rc.Items))
	for i, item := range rc.Items {
		items[i] = dto.ReceiptItemResponse{
			OrderItemID:   item.OrderItemID,
			GameTitle:     item.GameTitle,
			PublisherName: item.PublisherName,
			Amount:        item.Amount,
		}
	}
	return dto.ReceiptResponse{
		ID:              rc.ID,
		Number:          rc.Number,
		Kind:            string(rc.Kind),
		OrderID:         rc.OrderID,
		RefundRequestID: rc.RefundRequestID,
		UserID:          rc.UserID,
		BillingName:     rc.BillingName,
		BillingEmail:    rc.BillingEmail,
		BillingCountry:  rc.BillingCountry,
		Currency:        rc.Currency,
		Subtotal:        rc.Subtotal,
		TaxRate:         rc.TaxRate,
		TaxAmount:       rc.TaxAmount,
		Total:           rc.Total,
		PaymentMethod:   rc.PaymentMethod,
		CardBrand:       rc.CardBrand,
		CardLast4:       rc.CardLast4,
		IssuedAt:        rc.IssuedAt,
		Items:           items,
	}
}

func toListResponse(page crud.Page[Receipt], opts crud.ListOptions) dto.ReceiptListResponse {
	items := make([]dto.ReceiptResponse, len(page.Items))
	for i := range page.Items {
		items[i] = toResponse(&page.Items[i])
	}
	return dto.ReceiptListResponse{
		Items:  items,
		Total:  page.Total,
		Limit:  opts.Limit,
		Offset: opts.Offset,
	}
}
