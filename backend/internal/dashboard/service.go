package dashboard

import (
	"context"
	"log/slog"
)

const EventStats = "stats"

type Event struct {
	Name string
	Data any
}

type Stream interface {
	Subscribe() (events <-chan Event, unsubscribe func())
	Broadcast(e Event)
	Listening() bool
}

type Service struct {
	repo   Repository
	stream Stream
}

func NewService(repo Repository, stream Stream) *Service {
	return &Service{repo: repo, stream: stream}
}

func (s *Service) Subscribe() (<-chan Event, func()) {
	return s.stream.Subscribe()
}

func (s *Service) Stats(ctx context.Context) (Stats, error) {
	return s.repo.Stats(ctx)
}

func (s *Service) Publish(ctx context.Context, name string, data any) {
	if !s.stream.Listening() {
		return
	}
	s.stream.Broadcast(Event{Name: name, Data: data})
	stats, err := s.repo.Stats(context.WithoutCancel(ctx))
	if err != nil {
		slog.ErrorContext(ctx, "dashboard statistics not sent", "event", name, "error", err)
		return
	}
	s.stream.Broadcast(Event{Name: EventStats, Data: toStatsResponse(stats)})
}
