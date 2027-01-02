package review

import (
	"context"
	"errors"
	"log/slog"

	"ogs/internal/ai"
	"ogs/internal/game"
	"ogs/internal/platform/auth"
	"ogs/internal/platform/crud"
	"ogs/internal/review/dto"
	"ogs/internal/user"
)

const (
	HideThreshold = 0.8
	flagThreshold = 0.3

	EventQueued    = "review.queued"
	EventModerated = "review.moderated"

	decisionApprove = "approve"

	abuseQuestion     = "abusive"
	sentimentQuestion = "sentiment"
)

var questions = ai.Questions{
	Nouls: map[string]ai.Noul{abuseQuestion: {
		Instructions: "The review is toxic, hateful, harassing or spam",
		True:         "Insults or threatens people, contains hate speech, or is advertising or meaningless spam",
		False:        "An honest opinion about the game, even if it is very negative or uses mild swearing",
	}},
	Scores: map[string]ai.Score{sentimentQuestion: {
		Instructions: "Sentiment of the review towards the game",
		Levels:       []string{"Very negative", "Negative", "Neutral or mixed", "Positive", "Very positive"},
	}},
}

type Games interface {
	GetByID(ctx context.Context, id uint) (*game.Game, error)
}

type Events interface {
	Publish(ctx context.Context, name string, data any)
}

type GameReviews struct {
	Page    crud.Page[Review]
	Summary Summary
	Mine    *Review
}

type reviewState struct {
	Game   string `json:"game"`
	Review string `json:"review"`
}

type verdict struct {
	status   Status
	source   ai.DecisionSource
	analysis ai.ReviewAnalysis
}

type Service struct {
	repo   Repository
	games  Games
	judge  ai.Judge
	events Events
}

func NewService(repo Repository, games Games, judge ai.Judge, events Events) *Service {
	return &Service{repo: repo, games: games, judge: judge, events: events}
}

func (s *Service) ListByGame(ctx context.Context, viewer auth.Identity, gameID uint, opts crud.ListOptions) (*GameReviews, error) {
	if _, err := s.games.GetByID(ctx, gameID); err != nil {
		return nil, err
	}
	page, err := s.repo.ListVisible(ctx, gameID, viewer.UserID, opts)
	if err != nil {
		return nil, err
	}
	summary, err := s.repo.Summarize(ctx, gameID, viewer.UserID)
	if err != nil {
		return nil, err
	}
	mine, err := s.findOwn(ctx, viewer, gameID)
	if err != nil {
		return nil, err
	}
	return &GameReviews{Page: page, Summary: summary, Mine: mine}, nil
}

func (s *Service) GetByID(ctx context.Context, actor auth.Identity, id uint) (*Review, error) {
	rv, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if rv.Status == StatusHidden && !canManage(actor, rv) {
		return nil, ErrNotFound
	}
	return rv, nil
}

func (s *Service) Create(ctx context.Context, actor auth.Identity, gameID uint, req dto.CreateReviewRequest) (*Review, error) {
	g, err := s.games.GetByID(ctx, gameID)
	if err != nil {
		return nil, err
	}
	owns, err := s.repo.OwnsGame(ctx, actor.UserID, gameID)
	if err != nil {
		return nil, err
	}
	if !owns {
		return nil, ErrNotOwner
	}
	reviewed, err := s.repo.HasReviewed(ctx, actor.UserID, gameID)
	if err != nil {
		return nil, err
	}
	if reviewed {
		return nil, ErrAlreadyReviewed
	}

	v := s.assess(ctx, g.Title, req.Text)
	rv := &Review{
		UserID:         actor.UserID,
		GameID:         gameID,
		Rating:         req.Rating,
		Text:           req.Text,
		Status:         v.status,
		Analysis:       v.analysis,
		DecisionSource: v.source,
	}
	if err := s.repo.Create(ctx, rv); err != nil {
		return nil, err
	}
	created, err := s.repo.GetByID(ctx, rv.ID)
	if err != nil {
		return nil, err
	}
	if inQueue(created) {
		s.events.Publish(ctx, EventQueued, toModerationResponse(created))
	}
	return created, nil
}

func (s *Service) Update(ctx context.Context, actor auth.Identity, id uint, req dto.UpdateReviewRequest) (*Review, error) {
	rv, err := s.getManaged(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	readAt := rv.UpdatedAt

	checked := req.Text != rv.Text
	if checked {
		applyVerdict(rv, s.assess(ctx, rv.Game.Title, req.Text), isAdministrator(actor))
	}
	rv.Rating = req.Rating
	rv.Text = req.Text

	if err := s.repo.UpdateUnchanged(ctx, rv, readAt); err != nil {
		return nil, err
	}
	if checked && !isAdministrator(actor) && rv.DecisionSource != ai.SourceAdmin && inQueue(rv) {
		s.events.Publish(ctx, EventQueued, toModerationResponse(rv))
	}
	return rv, nil
}

func (s *Service) Delete(ctx context.Context, actor auth.Identity, id uint) error {
	if _, err := s.getManaged(ctx, actor, id); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) ListQueue(ctx context.Context, filter dto.ModerationFilter, opts crud.ListOptions) (crud.Page[Review], error) {
	return s.repo.ListQueue(ctx, QueueFilter{
		Status:         Status(filter.Status),
		DecisionSource: ai.DecisionSource(filter.DecisionSource),
	}, opts)
}

func (s *Service) Moderate(ctx context.Context, actor auth.Identity, req dto.ModerateReviewRequest) (*Review, error) {
	status := StatusHidden
	if req.Decision == decisionApprove {
		status = StatusPublished
	}
	if err := s.repo.Moderate(ctx, req.ReviewID, status, actor.UserID); err != nil {
		return nil, err
	}
	rv, err := s.repo.GetByID(ctx, req.ReviewID)
	if err != nil {
		return nil, err
	}
	s.events.Publish(ctx, EventModerated, toModerationResponse(rv))
	return rv, nil
}

func (s *Service) findOwn(ctx context.Context, viewer auth.Identity, gameID uint) (*Review, error) {
	if viewer.UserID == 0 {
		return nil, nil
	}
	rv, err := s.repo.GetByAuthor(ctx, viewer.UserID, gameID)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	return rv, err
}

func (s *Service) getManaged(ctx context.Context, actor auth.Identity, id uint) (*Review, error) {
	rv, err := s.GetByID(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if !canManage(actor, rv) {
		return nil, ErrNotAuthor
	}
	return rv, nil
}

func (s *Service) assess(ctx context.Context, gameTitle, text string) verdict {
	answers, err := s.judge.Ask(ctx, reviewState{Game: gameTitle, Review: text}, questions)
	if err != nil {
		level := slog.LevelError
		if errors.Is(err, ai.ErrUnavailable) {
			level = slog.LevelWarn
		}
		slog.Log(ctx, level, "review not checked by jev, sent to moderation", "error", err)
		return verdict{status: StatusFlagged, source: ai.SourcePolicy}
	}

	abuse := answers.Nouls[abuseQuestion]
	sentiment := answers.Scores[sentimentQuestion].Score
	status, outcome := StatusPublished, ai.OutcomeAuto
	switch {
	case abuse >= HideThreshold:
		status = StatusHidden
	case abuse >= flagThreshold:
		status, outcome = StatusFlagged, ai.OutcomeEscalated
	}
	return verdict{
		status:   status,
		source:   ai.SourceAI,
		analysis: ai.ReviewAnalysis{AbuseProbability: &abuse, SentimentScore: &sentiment, Outcome: &outcome},
	}
}

func applyVerdict(rv *Review, v verdict, byAdministrator bool) {
	rv.Analysis = v.analysis
	checked := v.source == ai.SourceAI
	hiddenByAdministrator := rv.Status == StatusHidden && rv.DecisionSource == ai.SourceAdmin
	if byAdministrator || hiddenByAdministrator || rv.Status == StatusHidden && !checked {
		if checked {
			outcome := ai.OutcomeEscalated
			rv.Analysis.Outcome = &outcome
		}
		return
	}
	rv.Status = v.status
	rv.DecisionSource = v.source
	rv.ModeratedByID = nil
	rv.ModeratedAt = nil
}

func inQueue(rv *Review) bool {
	return rv.Status == StatusFlagged || rv.Status == StatusHidden
}

func canManage(actor auth.Identity, rv *Review) bool {
	return rv.UserID == actor.UserID || isAdministrator(actor)
}

func isAdministrator(actor auth.Identity) bool {
	return actor.Role == string(user.RoleAdministrator)
}
