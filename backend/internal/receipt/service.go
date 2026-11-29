package receipt

import (
	"context"
	"time"

	"ogs/internal/platform/auth"
	"ogs/internal/platform/crud"
	"ogs/internal/receipt/dto"
	"ogs/internal/user"
)

const dateLayout = "2006-01-02"

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, actor auth.Identity, filter dto.ReceiptFilter, opts crud.ListOptions) (crud.Page[Receipt], error) {
	f := Filter{UserID: filter.UserID, OrderID: filter.OrderID, Kind: Kind(filter.Kind)}
	if !isAdministrator(actor) {
		f.UserID = &actor.UserID
	}
	from, err := parseDate(filter.From)
	if err != nil {
		return crud.Page[Receipt]{}, err
	}
	to, err := parseDate(filter.To)
	if err != nil {
		return crud.Page[Receipt]{}, err
	}
	if from != nil && to != nil && from.After(*to) {
		return crud.Page[Receipt]{}, ErrInvalidDateRange
	}
	f.IssuedFrom = from
	if to != nil {
		before := to.AddDate(0, 0, 1)
		f.IssuedBefore = &before
	}
	return s.repo.ListFiltered(ctx, f, opts)
}

func (s *Service) GetByID(ctx context.Context, actor auth.Identity, id uint) (*Receipt, error) {
	rc, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if rc.UserID != actor.UserID && !isAdministrator(actor) {
		return nil, ErrNotOwnReceipt
	}
	return rc, nil
}

func parseDate(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	t, err := time.Parse(dateLayout, value)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func isAdministrator(actor auth.Identity) bool {
	return actor.Role == string(user.RoleAdministrator)
}
