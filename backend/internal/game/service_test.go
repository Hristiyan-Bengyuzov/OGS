package game

import (
	"context"
	"errors"
	"testing"

	"ogs/internal/game/dto"
	"ogs/internal/platform/apperr"
	"ogs/internal/platform/crud"
)

type fakeRepository struct {
	Repository
	filter *Filter
}

func (f *fakeRepository) ListFiltered(_ context.Context, filter Filter, _ crud.ListOptions) (crud.Page[Game], error) {
	f.filter = &filter
	return crud.Page[Game]{}, nil
}

func TestListRefusesReversedRanges(t *testing.T) {
	low, high := int64(100), int64(200)
	for name, tc := range map[string]struct {
		filter dto.GameFilter
		field  string
	}{
		"prices": {filter: dto.GameFilter{MinPrice: &high, MaxPrice: &low}, field: "maxPrice"},
		"dates":  {filter: dto.GameFilter{ReleasedFrom: "2020-01-02", ReleasedTo: "2020-01-01"}, field: "releasedTo"},
	} {
		t.Run(name, func(t *testing.T) {
			repo := &fakeRepository{}
			s := NewService(repo, nil, nil, nil, nil, nil)
			_, err := s.List(context.Background(), tc.filter, crud.ListOptions{})
			var appErr *apperr.Error
			if !errors.As(err, &appErr) || appErr.Kind != apperr.KindInvalid || appErr.Fields[tc.field] == "" {
				t.Errorf("got %v, want a validation error for %s", err, tc.field)
			}
			if repo.filter != nil {
				t.Error("the repository was asked for games")
			}
		})
	}
}

func TestListPassesReleaseDates(t *testing.T) {
	for name, tc := range map[string]struct {
		from, to string
	}{
		"none":     {},
		"from":     {from: "2020-01-01"},
		"to":       {to: "2020-12-31"},
		"both":     {from: "2020-01-01", to: "2020-12-31"},
		"same day": {from: "2020-02-29", to: "2020-02-29"},
	} {
		t.Run(name, func(t *testing.T) {
			repo := &fakeRepository{}
			s := NewService(repo, nil, nil, nil, nil, nil)
			if _, err := s.List(context.Background(), dto.GameFilter{ReleasedFrom: tc.from, ReleasedTo: tc.to}, crud.ListOptions{}); err != nil {
				t.Fatal(err)
			}
			var from, to string
			if repo.filter.ReleasedFrom != nil {
				from = repo.filter.ReleasedFrom.Format(dateLayout)
			}
			if repo.filter.ReleasedTo != nil {
				to = repo.filter.ReleasedTo.Format(dateLayout)
			}
			if from != tc.from || to != tc.to {
				t.Errorf("got %q to %q, want %q to %q", from, to, tc.from, tc.to)
			}
		})
	}
}
