package refund

import (
	"ogs/internal/order"
	"ogs/internal/platform/auth"
	"ogs/internal/platform/crud"
	"ogs/internal/refund/dto"
)

func toResponse(rr *RefundRequest, o order.Order, viewer auth.Identity) dto.RefundResponse {
	res := dto.RefundResponse{
		ID:             rr.ID,
		UserID:         rr.UserID,
		OrderID:        rr.OrderItem.OrderID,
		OrderItemID:    rr.OrderItemID,
		Game:           dto.RefundGame{ID: rr.OrderItem.GameID, Title: rr.OrderItem.Game.Title},
		Amount:         rr.OrderItem.Price,
		Currency:       o.Currency,
		Reason:         string(rr.Reason),
		Description:    rr.Description,
		Status:         string(rr.Status),
		DecisionSource: text(rr.DecisionSource),
		DecidedAt:      rr.DecidedAt,
		CreatedAt:      rr.CreatedAt,
		UpdatedAt:      rr.UpdatedAt,
	}
	if isAdministrator(viewer) {
		res.DecidedByID = rr.DecidedByID
		res.Analysis = &dto.RefundAnalysis{
			ReasonCategory:    rr.Analysis.ReasonCategory,
			ReasonProbability: rr.Analysis.ReasonProbability,
			AbuseProbability:  rr.Analysis.AbuseProbability,
			Outcome:           text(rr.Analysis.Outcome),
		}
	}
	return res
}

func toDetailsResponse(d *Details, viewer auth.Identity) dto.RefundResponse {
	res := toResponse(d.Request, d.Order, viewer)
	if d.Customer != nil {
		res.Customer = &dto.RefundCustomer{
			DownloadCount:   d.Customer.DownloadCount,
			PaidAt:          d.Order.PaidAt,
			PendingRefunds:  d.Customer.History.Pending,
			ApprovedRefunds: d.Customer.History.Approved,
			RejectedRefunds: d.Customer.History.Rejected,
			FailedRefunds:   d.Customer.History.Failed,
		}
	}
	return res
}

func toListResponse(l *Listing, opts crud.ListOptions, viewer auth.Identity) dto.RefundListResponse {
	items := make([]dto.RefundResponse, len(l.Page.Items))
	for i := range l.Page.Items {
		rr := &l.Page.Items[i]
		items[i] = toResponse(rr, l.Orders[rr.OrderItem.OrderID], viewer)
	}
	return dto.RefundListResponse{
		Items:  items,
		Total:  l.Page.Total,
		Limit:  opts.Limit,
		Offset: opts.Offset,
	}
}

func text[T ~string](v *T) *string {
	if v == nil {
		return nil
	}
	s := string(*v)
	return &s
}
