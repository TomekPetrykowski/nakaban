package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"nabakan/internal/store"
	"nabakan/internal/workflow"
)

const (
	keepNotifications = 500
	listNotifications = 100
)

// notify records a notification about what the agent did to c. Only agent actions notify:
// the user knows what they did themselves.
func (w *writer) notify(c *store.Card, kind, text string) error {
	if w.actor != workflow.Agent {
		return nil
	}
	n := &store.Notification{BoardID: c.BoardID, Board: c.Board, CardID: &c.ID, Card: c.Ref, Kind: kind, Text: text, At: w.now}
	if err := w.tx.InsertNotification(n); err != nil {
		return err
	}
	if err := w.tx.PruneNotifications(keepNotifications); err != nil {
		return err
	}
	b, card := c.BoardID, c.ID
	w.later = append(w.later, change{board: &b, card: &card, typ: "notification.created", payload: n})
	return nil
}

// ListNotifications returns the newest notifications, optionally only unread ones.
func (s *Service) ListNotifications(ctx context.Context, unreadOnly bool) ([]*store.Notification, error) {
	var out []*store.Notification
	err := s.read(ctx, func(tx *store.Tx) error {
		var err error
		out, err = tx.ListNotifications(unreadOnly, listNotifications)
		return err
	})
	return out, err
}

// MarkNotificationRead marks one notification read.
func (s *Service) MarkNotificationRead(ctx context.Context, id int64) error {
	return s.write(ctx, workflow.User, func(w *writer) error {
		ok, err := w.tx.MarkNotificationRead(id, w.now)
		if err != nil {
			return err
		}
		if !ok {
			return notFound("notification")
		}
		w.emitGlobal("notification.read", map[string]int64{"id": id})
		return nil
	})
}

// MarkAllNotificationsRead marks every notification read.
func (s *Service) MarkAllNotificationsRead(ctx context.Context) error {
	return s.write(ctx, workflow.User, func(w *writer) error {
		if err := w.tx.MarkAllNotificationsRead(w.now); err != nil {
			return err
		}
		w.emitGlobal("notification.read-all", map[string]string{})
		return nil
	})
}

// ---------- Claude Code hooks ----------

// DefaultHookMessage is used when a hook sends no message.
const DefaultHookMessage = "Claude Code is waiting for your input"

// HookAttention flags the card the agent is working on: the most recently changed card in
// progress on the board. It returns nil when nothing is in progress, which is not an error:
// hooks fire whether or not the session uses the board.
func (s *Service) HookAttention(ctx context.Context, slug, message string) (*store.Card, error) {
	message = strings.TrimSpace(message)
	if message == "" {
		message = DefaultHookMessage
	}
	v, err := s.GetBoard(ctx, slug, nil)
	if err != nil {
		return nil, err
	}
	var working []*store.Card
	for _, c := range v.Cards {
		if c.Status == string(workflow.InProgress) {
			working = append(working, c)
		}
	}
	if len(working) == 0 {
		return nil, nil
	}
	// Timestamps have millisecond precision, so ties are common: the newer card wins, which is
	// the one most recently touched when one mutation changes several cards.
	sort.Slice(working, func(i, j int) bool {
		if working[i].UpdatedAt != working[j].UpdatedAt {
			return working[i].UpdatedAt > working[j].UpdatedAt
		}
		return working[i].ID > working[j].ID
	})
	return s.SetAttention(ctx, workflow.Agent, working[0].Ref, message)
}

// HookClear removes the attention flag from every card on the board: the user has answered.
func (s *Service) HookClear(ctx context.Context, slug string) (int, error) {
	v, err := s.GetBoard(ctx, slug, nil)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, c := range v.Cards {
		if c.Attention == nil {
			continue
		}
		if _, err := s.ClearAttention(ctx, workflow.Agent, c.Ref); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

func clip(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)
	return string(r[:max-1]) + "…"
}

func threadsText(n int) string {
	if n == 1 {
		return "1 review comment"
	}
	return fmt.Sprintf("%d review comments", n)
}
