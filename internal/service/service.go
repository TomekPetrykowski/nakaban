// Package service implements every domain operation. REST (actor = user) and MCP
// (actor = agent) are thin adapters over it. Each mutation runs in one transaction, checks
// internal/workflow, stores an event and publishes it after commit.
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"nabakan/internal/events"
	"nabakan/internal/store"
	"nabakan/internal/workflow"
)

// Service is the domain layer.
type Service struct {
	db  *store.DB
	hub *events.Hub
	// fileDir holds uploaded images as <sha[:2]>/<sha>.<ext>.
	fileDir string
}

// New creates a service. Uploaded files are kept in fileDir.
func New(db *store.DB, hub *events.Hub, fileDir string) *Service {
	return &Service{db: db, hub: hub, fileDir: fileDir}
}

// Hub returns the event hub, for SSE.
func (s *Service) Hub() *events.Hub { return s.hub }

// Kind classifies errors for the transport layers.
type Kind int

const (
	// Invalid input (HTTP 400).
	Invalid Kind = iota + 1
	// NotFound: the board, card or sprint does not exist (HTTP 404).
	NotFound
	// Conflict: e.g. a slug or key that is taken (HTTP 409).
	Conflict
	// Rule: a workflow rule forbids the action (HTTP 422, MCP tool error).
	Rule
)

// Error is a service error with a message meant for the person or agent that caused it.
type Error struct {
	Kind    Kind
	Message string
}

func (e *Error) Error() string { return e.Message }

func invalid(format string, args ...any) error {
	return &Error{Kind: Invalid, Message: fmt.Sprintf(format, args...)}
}

func notFound(what string) error {
	return &Error{Kind: NotFound, Message: what + " not found"}
}

func conflict(format string, args ...any) error {
	return &Error{Kind: Conflict, Message: fmt.Sprintf(format, args...)}
}

// rule converts a workflow error into a service error and passes others through.
func rule(err error) error {
	var we *workflow.Error
	if errors.As(err, &we) {
		return &Error{Kind: Rule, Message: we.Message}
	}
	return err
}

// KindOf returns the error's kind, or 0 for unexpected errors.
func KindOf(err error) Kind {
	var se *Error
	if errors.As(err, &se) {
		return se.Kind
	}
	return 0
}

// change is one event recorded inside a write.
type change struct {
	board   *int64
	card    *int64
	typ     string
	payload any
}

// writer collects events during a write; they are stored in the same transaction and
// published once it commits.
type writer struct {
	tx      *store.Tx
	actor   workflow.Actor
	now     string
	changes []change
	// later events go out after changes, so a notification follows the card it is about.
	later []change
}

func (w *writer) emit(typ string, boardID int64, cardID *int64, payload any) {
	b := boardID
	w.changes = append(w.changes, change{board: &b, card: cardID, typ: typ, payload: payload})
}

// emitGlobal records an event that belongs to no board.
func (w *writer) emitGlobal(typ string, payload any) {
	w.changes = append(w.changes, change{typ: typ, payload: payload})
}

func (s *Service) write(ctx context.Context, actor workflow.Actor, fn func(w *writer) error) error {
	var stored []*store.Event
	err := s.db.Tx(ctx, func(tx *store.Tx) error {
		w := &writer{tx: tx, actor: actor, now: store.Now()}
		if err := fn(w); err != nil {
			return err
		}
		for _, c := range append(w.changes, w.later...) {
			body, err := json.Marshal(c.payload)
			if err != nil {
				return err
			}
			e := &store.Event{BoardID: c.board, CardID: c.card, Type: c.typ, Actor: string(actor), Payload: string(body), CreatedAt: w.now}
			if err := tx.InsertEvent(e); err != nil {
				return err
			}
			if c.board != nil {
				if b, err := tx.BoardByID(*c.board); err == nil {
					e.Board = b.Slug
				}
			}
			stored = append(stored, e)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, e := range stored {
		s.hub.Publish(e)
	}
	return nil
}

func (s *Service) read(ctx context.Context, fn func(tx *store.Tx) error) error {
	return s.db.View(ctx, fn)
}

// EventsAfter returns stored events after id, for SSE replay.
func (s *Service) EventsAfter(ctx context.Context, after int64, boardID *int64, limit int) ([]*store.Event, error) {
	var out []*store.Event
	err := s.read(ctx, func(tx *store.Tx) error {
		var err error
		out, err = tx.EventsAfter(after, boardID, limit)
		return err
	})
	return out, err
}
