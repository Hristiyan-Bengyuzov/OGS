package eventhub

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"ogs/internal/dashboard"

	"github.com/jackc/pgx/v5"
	"gorm.io/gorm"
)

const (
	channel          = "dashboard_events"
	broadcastTimeout = 5 * time.Second
	reconnectDelay   = 2 * time.Second
)

var _ dashboard.Stream = (*Shared)(nil)

type message struct {
	Name string          `json:"name"`
	Data json.RawMessage `json:"data"`
}

type Shared struct {
	db  *gorm.DB
	dsn string
	hub *Hub
}

func NewShared(db *gorm.DB, dsn string, hub *Hub) *Shared {
	return &Shared{db: db, dsn: dsn, hub: hub}
}

func (s *Shared) Subscribe() (<-chan dashboard.Event, func()) {
	return s.hub.Subscribe()
}

func (s *Shared) Listening() bool {
	return true
}

func (s *Shared) Broadcast(e dashboard.Event) {
	if err := s.notify(e); err != nil {
		slog.Error("dashboard event not shared", "event", e.Name, "error", err)
	}
}

func (s *Shared) Listen(ctx context.Context) {
	for ctx.Err() == nil {
		err := s.receive(ctx)
		if ctx.Err() != nil {
			return
		}
		slog.Warn("dashboard events interrupted, reconnecting", "error", err)
		s.hub.Disconnect()
		select {
		case <-ctx.Done():
		case <-time.After(reconnectDelay):
		}
	}
}

func (s *Shared) notify(e dashboard.Event) error {
	data, err := json.Marshal(e.Data)
	if err != nil {
		return fmt.Errorf("encode event data: %w", err)
	}
	payload, err := json.Marshal(message{Name: e.Name, Data: data})
	if err != nil {
		return fmt.Errorf("encode event: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), broadcastTimeout)
	defer cancel()
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, part := range split(payload) {
			if err := tx.Exec("SELECT pg_notify(?, ?)", channel, part).Error; err != nil {
				return fmt.Errorf("notify: %w", err)
			}
		}
		return nil
	})
}

func (s *Shared) receive(ctx context.Context) error {
	conn, err := pgx.Connect(ctx, s.dsn)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer conn.Close(context.WithoutCancel(ctx))
	if _, err := conn.Exec(ctx, "LISTEN "+channel); err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	s.hub.Disconnect()

	var parts assembler
	for {
		n, err := conn.WaitForNotification(ctx)
		if err != nil {
			return fmt.Errorf("wait for notification: %w", err)
		}
		payload, complete, err := parts.add(n.Payload)
		if err != nil {
			slog.Error("dashboard event not readable", "error", err)
			continue
		}
		if !complete {
			continue
		}
		var m message
		if err := json.Unmarshal(payload, &m); err != nil {
			slog.Error("dashboard event not readable", "error", err)
			continue
		}
		s.hub.Broadcast(dashboard.Event{Name: m.Name, Data: m.Data})
	}
}
