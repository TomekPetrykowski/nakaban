package service

import (
	"context"
	"regexp"
	"strings"

	"nabakan/internal/store"
	"nabakan/internal/workflow"
)

var (
	slugRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	keyRe  = regexp.MustCompile(`^[A-Z][A-Z0-9]{0,3}$`)
)

// BoardInput creates or edits a board.
type BoardInput struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Key         string `json:"key"`
	Description string `json:"description"`
}

// BoardSummary is one row of the board list.
type BoardSummary struct {
	*store.Board
	Stats  *store.BoardCounts `json:"stats"`
	Sprint *store.Sprint      `json:"sprint"`
}

// BoardView is a board with its sprints and the cards on screen.
type BoardView struct {
	Board   *store.Board    `json:"board"`
	Sprints []*store.Sprint `json:"sprints"`
	// Viewing is the sprint whose cards are listed: the active one by default, a closed
	// one when asked for, nil when the board has no active sprint.
	Viewing *store.Sprint `json:"viewing"`
	Cards   []*store.Card `json:"cards"`
}

// ListBoards returns all boards that are not archived, with counts.
func (s *Service) ListBoards(ctx context.Context) ([]BoardSummary, error) {
	out := []BoardSummary{}
	err := s.read(ctx, func(tx *store.Tx) error {
		boards, err := tx.ListBoards()
		if err != nil {
			return err
		}
		for _, b := range boards {
			sp, err := tx.ActiveSprint(b.ID)
			if err != nil {
				return err
			}
			var sid *int64
			if sp != nil {
				sid = &sp.ID
			}
			counts, err := tx.CountCards(b.ID, sid)
			if err != nil {
				return err
			}
			out = append(out, BoardSummary{Board: b, Stats: counts, Sprint: sp})
		}
		return nil
	})
	return out, err
}

// CreateBoard creates a board.
func (s *Service) CreateBoard(ctx context.Context, actor workflow.Actor, in BoardInput) (*store.Board, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Slug = strings.TrimSpace(in.Slug)
	in.Key = strings.ToUpper(strings.TrimSpace(in.Key))
	switch {
	case actor != workflow.User:
		return nil, &Error{Kind: Rule, Message: "only the user creates boards"}
	case in.Name == "" || len(in.Name) > 100:
		return nil, invalid("the name must be 1 to 100 characters")
	case len(in.Slug) > 40 || !slugRe.MatchString(in.Slug):
		return nil, invalid("the address may contain lowercase letters, digits and single dashes, up to 40 characters")
	case !keyRe.MatchString(in.Key):
		return nil, invalid("the card prefix must be 1 to 4 capital letters or digits, starting with a letter")
	}
	b := &store.Board{Name: in.Name, Slug: in.Slug, Key: in.Key, Description: strings.TrimSpace(in.Description)}
	err := s.write(ctx, actor, func(w *writer) error {
		if _, err := w.tx.BoardBySlug(in.Slug); err == nil {
			return conflict("a board with the address %q already exists", in.Slug)
		}
		if _, err := w.tx.BoardByKey(in.Key); err == nil {
			return conflict("the card prefix %q is used by another board", in.Key)
		}
		b.CreatedAt = w.now
		if err := w.tx.CreateBoard(b); err != nil {
			if store.IsUniqueViolation(err) {
				return conflict("the address or card prefix is already taken, possibly by an archived board")
			}
			return err
		}
		w.emit("board.created", b.ID, nil, b)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return b, nil
}

// GetBoard returns a board with its sprints and cards. sprintID selects a sprint to view
// (closed sprints are history); nil means the current work: backlog plus active sprint.
func (s *Service) GetBoard(ctx context.Context, slug string, sprintID *int64) (*BoardView, error) {
	var v BoardView
	err := s.read(ctx, func(tx *store.Tx) error {
		b, err := boardBySlug(tx, slug)
		if err != nil {
			return err
		}
		v.Board = b
		if v.Sprints, err = tx.ListSprints(b.ID); err != nil {
			return err
		}
		if sprintID != nil {
			sp, err := tx.SprintByID(*sprintID)
			if err != nil {
				return notFoundAs(err, "sprint")
			}
			if sp.BoardID != b.ID {
				return notFound("sprint")
			}
			v.Viewing = sp
		} else if v.Viewing, err = tx.ActiveSprint(b.ID); err != nil {
			return err
		}
		history := v.Viewing != nil && v.Viewing.Status == "closed"
		var sid *int64
		if v.Viewing != nil {
			sid = &v.Viewing.ID
		}
		v.Cards, err = tx.ListCards(b.ID, sid, !history)
		if v.Cards == nil {
			v.Cards = []*store.Card{}
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// UpdateBoard edits a board's name and description.
func (s *Service) UpdateBoard(ctx context.Context, actor workflow.Actor, slug string, name, description *string) (*store.Board, error) {
	if actor != workflow.User {
		return nil, &Error{Kind: Rule, Message: "only the user edits boards"}
	}
	var b *store.Board
	err := s.write(ctx, actor, func(w *writer) error {
		var err error
		if b, err = boardBySlug(w.tx, slug); err != nil {
			return err
		}
		if name != nil {
			n := strings.TrimSpace(*name)
			if n == "" || len(n) > 100 {
				return invalid("the name must be 1 to 100 characters")
			}
			b.Name = n
		}
		if description != nil {
			b.Description = strings.TrimSpace(*description)
		}
		if err := w.tx.UpdateBoard(b); err != nil {
			return err
		}
		w.emit("board.updated", b.ID, nil, b)
		return nil
	})
	return b, err
}

// ArchiveBoard hides a board from the list and from agents.
func (s *Service) ArchiveBoard(ctx context.Context, actor workflow.Actor, slug string) error {
	if actor != workflow.User {
		return &Error{Kind: Rule, Message: "only the user archives boards"}
	}
	return s.write(ctx, actor, func(w *writer) error {
		b, err := boardBySlug(w.tx, slug)
		if err != nil {
			return err
		}
		if err := w.tx.ArchiveBoard(b.ID, w.now); err != nil {
			return err
		}
		w.emit("board.archived", b.ID, nil, map[string]string{"slug": b.Slug})
		return nil
	})
}

func boardBySlug(tx *store.Tx, slug string) (*store.Board, error) {
	b, err := tx.BoardBySlug(slug)
	if err != nil {
		return nil, notFoundAs(err, "board")
	}
	return b, nil
}

func notFoundAs(err error, what string) error {
	if err == store.ErrNotFound || KindOf(err) == NotFound {
		return notFound(what)
	}
	return err
}
