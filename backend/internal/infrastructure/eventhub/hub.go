package eventhub

import (
	"sync"

	"ogs/internal/dashboard"
)

const bufferSize = 64

var _ dashboard.Stream = (*Hub)(nil)

type Hub struct {
	mu     sync.Mutex
	subs   map[chan dashboard.Event]struct{}
	closed bool
}

func New() *Hub {
	return &Hub{subs: make(map[chan dashboard.Event]struct{})}
}

func (h *Hub) Subscribe() (<-chan dashboard.Event, func()) {
	ch := make(chan dashboard.Event, bufferSize)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		close(ch)
		return ch, func() {}
	}
	h.subs[ch] = struct{}{}
	return ch, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.drop(ch)
	}
}

func (h *Hub) Broadcast(e dashboard.Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs {
		select {
		case ch <- e:
		default:
			h.drop(ch)
		}
	}
}

func (h *Hub) Listening() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.subs) > 0
}

func (h *Hub) Disconnect() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs {
		h.drop(ch)
	}
}

func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	for ch := range h.subs {
		h.drop(ch)
	}
}

func (h *Hub) drop(ch chan dashboard.Event) {
	if _, ok := h.subs[ch]; ok {
		delete(h.subs, ch)
		close(ch)
	}
}
