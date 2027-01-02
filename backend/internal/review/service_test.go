package review

import (
	"context"
	"errors"
	"testing"

	"ogs/internal/ai"
	"ogs/internal/game"
	"ogs/internal/platform/auth"
	"ogs/internal/platform/crud"
	"ogs/internal/review/dto"
	"ogs/internal/user"
)

var author = auth.Identity{UserID: 7, Role: string(user.RoleCustomer)}

type fakeRepository struct {
	Repository
	owns, reviewed bool
	saved          *Review
}

func (f *fakeRepository) OwnsGame(context.Context, uint, uint) (bool, error) { return f.owns, nil }

func (f *fakeRepository) HasReviewed(context.Context, uint, uint) (bool, error) {
	return f.reviewed, nil
}

func (f *fakeRepository) ListVisible(context.Context, uint, uint, crud.ListOptions) (crud.Page[Review], error) {
	return crud.Page[Review]{}, nil
}

func (f *fakeRepository) Summarize(context.Context, uint, uint) (Summary, error) {
	return Summary{}, nil
}

func (f *fakeRepository) GetByAuthor(_ context.Context, userID, _ uint) (*Review, error) {
	if f.saved == nil || f.saved.UserID != userID {
		return nil, ErrNotFound
	}
	return f.saved, nil
}

func (f *fakeRepository) Create(_ context.Context, rv *Review) error {
	f.saved = rv
	return nil
}

func (f *fakeRepository) GetByID(context.Context, uint) (*Review, error) { return f.saved, nil }

type fakeGames struct{}

func (fakeGames) GetByID(_ context.Context, id uint) (*game.Game, error) {
	return &game.Game{ID: id, Title: "Portal 2"}, nil
}

type fakeJudge struct {
	abuse float64
	err   error
}

func (f fakeJudge) Ask(context.Context, any, ai.Questions) (ai.Answers, error) {
	return ai.Answers{Nouls: map[string]float64{abuseQuestion: f.abuse}}, f.err
}

type fakeEvents struct{ names []string }

func (f *fakeEvents) Publish(_ context.Context, name string, _ any) { f.names = append(f.names, name) }

func newRequest() dto.CreateReviewRequest {
	return dto.CreateReviewRequest{ReviewFields: dto.ReviewFields{Rating: 4, Text: "Clever puzzles."}}
}

func TestCreateModerates(t *testing.T) {
	for name, tc := range map[string]struct {
		judge  fakeJudge
		status Status
		source ai.DecisionSource
		events int
	}{
		"friendly":          {fakeJudge{abuse: 0.29}, StatusPublished, ai.SourceAI, 0},
		"doubtful":          {fakeJudge{abuse: 0.3}, StatusFlagged, ai.SourceAI, 1},
		"abusive":           {fakeJudge{abuse: 0.8}, StatusHidden, ai.SourceAI, 1},
		"judge unavailable": {fakeJudge{err: ai.ErrUnavailable}, StatusFlagged, ai.SourcePolicy, 1},
	} {
		t.Run(name, func(t *testing.T) {
			events := &fakeEvents{}
			rv, err := NewService(&fakeRepository{owns: true}, fakeGames{}, tc.judge, events).Create(t.Context(), author, 1, newRequest())
			if err != nil {
				t.Fatal(err)
			}
			if rv.Status != tc.status || rv.DecisionSource != tc.source || len(events.names) != tc.events {
				t.Errorf("got %q from %q with events %v", rv.Status, rv.DecisionSource, events.names)
			}
		})
	}
}

func TestCreateRefuses(t *testing.T) {
	for name, tc := range map[string]struct {
		repo fakeRepository
		want error
	}{
		"not an owner":     {fakeRepository{}, ErrNotOwner},
		"already reviewed": {fakeRepository{owns: true, reviewed: true}, ErrAlreadyReviewed},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := NewService(&tc.repo, fakeGames{}, fakeJudge{}, &fakeEvents{}).Create(t.Context(), author, 1, newRequest())
			if !errors.Is(err, tc.want) || tc.repo.saved != nil {
				t.Errorf("got error %v, want %v", err, tc.want)
			}
		})
	}
}

func TestHiddenReviewsAreOnlyShownToTheirAuthor(t *testing.T) {
	repo := &fakeRepository{saved: &Review{ID: 1, UserID: author.UserID, Status: StatusHidden}}
	service := NewService(repo, fakeGames{}, fakeJudge{}, &fakeEvents{})
	if _, err := service.GetByID(t.Context(), author, 1); err != nil {
		t.Errorf("the author got error %v", err)
	}
	if _, err := service.GetByID(t.Context(), stranger, 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("a stranger got error %v, want ErrNotFound", err)
	}
}

func TestListCarriesTheViewersOwnReview(t *testing.T) {
	repo := &fakeRepository{saved: &Review{ID: 1, UserID: author.UserID, Status: StatusHidden}}
	service := NewService(repo, fakeGames{}, fakeJudge{}, &fakeEvents{})
	for name, tc := range map[string]struct {
		viewer auth.Identity
		want   bool
	}{
		"author":    {author, true},
		"stranger":  {stranger, false},
		"anonymous": {auth.Identity{}, false},
	} {
		t.Run(name, func(t *testing.T) {
			reviews, err := service.ListByGame(t.Context(), tc.viewer, 1, crud.ListOptions{})
			if err != nil {
				t.Fatal(err)
			}
			mine := toListResponse(reviews, crud.ListOptions{}, tc.viewer).MyReview
			if (mine != nil) != tc.want {
				t.Fatalf("got myReview %v", mine)
			}
			if mine != nil && *mine.Status != string(StatusPublished) {
				t.Errorf("the author got status %q", *mine.Status)
			}
		})
	}
}

func TestEditingCannotUndoAnAdministratorsDecision(t *testing.T) {
	rv := &Review{Status: StatusHidden, DecisionSource: ai.SourceAdmin}
	applyVerdict(rv, verdict{status: StatusPublished, source: ai.SourceAI}, false)
	if rv.Status != StatusHidden || rv.DecisionSource != ai.SourceAdmin {
		t.Errorf("got %q from %q", rv.Status, rv.DecisionSource)
	}
}
