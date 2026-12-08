// Package events fans out stored change events to live subscribers (the SSE streams).
package events

import (
	"sync"

	"nabakan/internal/store"
)

// Hub delivers published events to subscribers. Slow subscribers lose events instead of
// blocking writers; they notice the gap through event ids and resync.
type Hub struct {
	mu   sync.Mutex
	subs map[*Subscription]struct{}
}

// Subscription receives events for one board, or for all boards when Board is nil.
type Subscription struct {
	C     chan *store.Event
	board *int64
	hub   *Hub
}

// NewHub creates an empty hub.
func NewHub() *Hub {
	return &Hub{subs: map[*Subscription]struct{}{}}
}

// Subscribe starts receiving events; call Close when done.
func (h *Hub) Subscribe(board *int64) *Subscription {
	s := &Subscription{C: make(chan *store.Event, 64), board: board, hub: h}
	h.mu.Lock()
	h.subs[s] = struct{}{}
	h.mu.Unlock()
	return s
}

// Close stops the subscription.
func (s *Subscription) Close() {
	s.hub.mu.Lock()
	delete(s.hub.subs, s)
	s.hub.mu.Unlock()
}

// Publish sends e to every matching subscriber without blocking.
func (h *Hub) Publish(e *store.Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for s := range h.subs {
		if s.board != nil && (e.BoardID == nil || *e.BoardID != *s.board) {
			continue
		}
		select {
		case s.C <- e:
		default:
		}
	}
}
