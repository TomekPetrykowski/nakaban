package service

import (
	"context"
	"strings"

	"nakaban/internal/store"
	"nakaban/internal/workflow"
)

// CardInput creates a card.
type CardInput struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Status      string   `json:"status"`
	Checklist   []string `json:"checklist"`
}

// CardPatch edits a card; nil fields stay as they are.
type CardPatch struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
}

const maxTitle = 200

func cleanTitle(t string) (string, error) {
	t = strings.Join(strings.Fields(t), " ")
	if t == "" || len(t) > maxTitle {
		return "", invalid("the title must be 1 to %d characters", maxTitle)
	}
	return t, nil
}

// GetCard returns a card with its checklist.
func (s *Service) GetCard(ctx context.Context, ref string) (*store.Card, error) {
	var c *store.Card
	err := s.read(ctx, func(tx *store.Tx) error {
		var err error
		c, err = loadCard(tx, ref)
		return err
	})
	return c, err
}

func loadCard(tx *store.Tx, ref string) (*store.Card, error) {
	c, err := tx.CardByRef(ref)
	if err != nil {
		return nil, notFoundAs(err, "card "+ref)
	}
	return c, tx.LoadDetails(c)
}

func reloadCard(tx *store.Tx, id int64) (*store.Card, error) {
	c, err := tx.CardByID(id)
	if err != nil {
		return nil, err
	}
	return c, tx.LoadDetails(c)
}

// CreateCard adds a card to a board. Agents may only create in the backlog.
func (s *Service) CreateCard(
	ctx context.Context,
	actor workflow.Actor,
	slug string,
	in CardInput,
) (*store.Card, error) {
	if in.Status == "" {
		in.Status = string(workflow.Backlog)
	}
	status := workflow.Status(in.Status)
	if err := workflow.CanCreate(actor, status); err != nil {
		return nil, rule(err)
	}
	title, err := cleanTitle(in.Title)
	if err != nil {
		return nil, err
	}
	var card *store.Card
	err = s.write(ctx, actor, func(w *writer) error {
		b, err := boardBySlug(w.tx, slug)
		if err != nil {
			return err
		}
		c := &store.Card{
			BoardID:     b.ID,
			Title:       title,
			Description: strings.TrimSpace(in.Description),
			Status:      string(status),
			CreatedBy:   string(actor),
			CreatedAt:   w.now,
			UpdatedAt:   w.now,
		}
		if status != workflow.Backlog {
			sp, err := w.tx.ActiveSprint(b.ID)
			if err != nil {
				return err
			}
			if sp != nil {
				c.SprintID = &sp.ID
			}
			switch status {
			case workflow.InProgress:
				c.StartedAt = &w.now
			case workflow.Accepting:
				c.ReviewRound, c.ReviewState, c.SubmittedAt = 1, "pending", &w.now
			case workflow.Finished:
				c.FinishedAt = &w.now
			}
		}
		if c.Position, err = endPosition(w.tx, b.ID, string(status), c.SprintID); err != nil {
			return err
		}
		if c.Number, err = w.tx.TakeCardNumber(b.ID); err != nil {
			return err
		}
		if err := w.tx.InsertCard(c); err != nil {
			return err
		}
		if status == workflow.Accepting {
			if _, err := w.tx.InsertTimeline(c.ID, "submission", string(actor), "", "", c.ReviewRound, w.now); err != nil {
				return err
			}
		}
		for _, text := range in.Checklist {
			text = strings.TrimSpace(text)
			if text == "" {
				continue
			}
			if err := w.tx.AddChecklistItem(&store.ChecklistItem{CardID: c.ID, Text: text, UpdatedBy: string(actor), UpdatedAt: w.now}); err != nil {
				return err
			}
		}
		if card, err = reloadCard(w.tx, c.ID); err != nil {
			return err
		}
		w.emit("card.created", b.ID, &card.ID, card)
		return w.notify(card, "created", "was proposed by the agent")
	})
	return card, err
}

// UpdateCard edits title and description.
func (s *Service) UpdateCard(
	ctx context.Context,
	actor workflow.Actor,
	ref string,
	p CardPatch,
) (*store.Card, error) {
	return s.mutateCard(ctx, actor, ref, "card.updated", func(w *writer, c *store.Card) error {
		if p.Title != nil {
			t, err := cleanTitle(*p.Title)
			if err != nil {
				return err
			}
			c.Title = t
		}
		if p.Description != nil {
			c.Description = strings.TrimSpace(*p.Description)
		}
		return nil
	})
}

// MoveCard moves a card to a column, placed before the card beforeRef (or at the end).
func (s *Service) MoveCard(
	ctx context.Context,
	actor workflow.Actor,
	ref string,
	to string,
	beforeRef string,
) (*store.Card, error) {
	return s.move(ctx, actor, ref, to, beforeRef, "")
}

// SubmitForReview moves a card from in progress to accepting with a summary of the work.
func (s *Service) SubmitForReview(
	ctx context.Context,
	actor workflow.Actor,
	ref, summary string,
) (*store.Card, error) {
	return s.move(ctx, actor, ref, string(workflow.Accepting), "", strings.TrimSpace(summary))
}

func (s *Service) move(
	ctx context.Context,
	actor workflow.Actor,
	ref, to, beforeRef, summary string,
) (*store.Card, error) {
	target := workflow.Status(to)
	if !target.Valid() {
		return nil, invalid("unknown status %q", to)
	}
	return s.mutateCard(ctx, actor, ref, "card.moved", func(w *writer, c *store.Card) error {
		from := workflow.Status(c.Status)
		if err := workflow.CanMove(actor, from, target, workflow.Facts{OpenThreads: c.OpenThreads, OpenComments: c.OpenComments}); err != nil {
			return rule(err)
		}
		if err := placeCard(w, c, target, beforeRef); err != nil {
			return err
		}
		if target == workflow.Accepting && from != workflow.Accepting {
			if _, err := w.tx.InsertTimeline(c.ID, "submission", string(actor), "", summary, c.ReviewRound, w.now); err != nil {
				return err
			}
			return w.notify(c, "review", "is ready for review")
		}
		if from == workflow.Accepting && target == workflow.InProgress {
			return w.notify(
				c,
				"taken-back",
				"was taken back by the agent to address "+threadsText(c.OpenThreads),
			)
		}
		return nil
	})
}

// placeCard moves c to target (already allowed by the rules): sprint, position, timestamps
// and review state.
func placeCard(w *writer, c *store.Card, target workflow.Status, beforeRef string) error {
	from := workflow.Status(c.Status)
	sprint, err := sprintFor(w.tx, c, target)
	if err != nil {
		return err
	}
	c.SprintID = sprint

	var before *store.Card
	if beforeRef != "" {
		b, err := w.tx.CardByRef(beforeRef)
		if err != nil || b.BoardID != c.BoardID {
			return invalid("card %s is not on this board", beforeRef)
		}
		before = b
	}
	if c.Position, err = positionBefore(w.tx, c, string(target), before); err != nil {
		return err
	}
	if from == target {
		return nil
	}
	c.Status = string(target)

	switch target {
	case workflow.InProgress:
		if c.StartedAt == nil {
			c.StartedAt = &w.now
		}
		if from == workflow.Accepting {
			c.ReviewState = "changes_requested"
			if w.actor == workflow.Agent {
				if _, err := w.tx.InsertTimeline(c.ID, "taken-back", string(w.actor), "", "", c.ReviewRound, w.now); err != nil {
					return err
				}
			}
		}
	case workflow.Accepting:
		c.ReviewRound++
		c.ReviewState = "pending"
		c.SubmittedAt = &w.now
	case workflow.Finished:
		c.FinishedAt = &w.now
	}
	if target != workflow.Finished {
		c.FinishedAt = nil
	}
	return nil
}

// sprintFor decides the sprint of a card that moves to target: the backlog belongs to no
// sprint, reordering inside finished keeps the sprint, otherwise the card stays in its active
// sprint or joins the board's active sprint.
func sprintFor(tx *store.Tx, c *store.Card, target workflow.Status) (*int64, error) {
	if target == workflow.Backlog {
		return nil, nil
	}
	if target == workflow.Finished && c.Status == string(workflow.Finished) {
		return c.SprintID, nil
	}
	if c.SprintID != nil {
		sp, err := tx.SprintByID(*c.SprintID)
		if err != nil {
			return nil, err
		}
		if sp.Status == "active" {
			return c.SprintID, nil
		}
	}
	sp, err := tx.ActiveSprint(c.BoardID)
	if err != nil || sp == nil {
		return nil, err
	}
	return &sp.ID, nil
}

func endPosition(tx *store.Tx, boardID int64, status string, sprint *int64) (float64, error) {
	col, err := tx.ColumnPositions(boardID, status, sprint)
	if err != nil || len(col) == 0 {
		return 1, err
	}
	return col[len(col)-1].Position + 1, nil
}

// positionBefore returns a position that puts c right before `before` in the target column,
// or at the end. Positions are fractional, so a move updates one row.
func positionBefore(
	tx *store.Tx,
	c *store.Card,
	status string,
	before *store.Card,
) (float64, error) {
	all, err := tx.ColumnPositions(c.BoardID, status, c.SprintID)
	if err != nil {
		return 0, err
	}
	col := all[:0:0]
	for _, p := range all {
		if p.ID != c.ID {
			col = append(col, p)
		}
	}
	if before == nil || before.ID == c.ID {
		if len(col) == 0 {
			return 1, nil
		}
		return col[len(col)-1].Position + 1, nil
	}
	for i, p := range col {
		if p.ID == before.ID {
			if i == 0 {
				return p.Position - 1, nil
			}
			return (col[i-1].Position + p.Position) / 2, nil
		}
	}
	return 0, invalid("card %s is not in the %s column", before.Ref, status)
}

// DeleteCard removes a card. Only the user deletes cards.
func (s *Service) DeleteCard(ctx context.Context, actor workflow.Actor, ref string) error {
	if actor != workflow.User {
		return &Error{Kind: Rule, Message: "only the user deletes cards"}
	}
	return s.write(ctx, actor, func(w *writer) error {
		c, err := w.tx.CardByRef(ref)
		if err != nil {
			return notFoundAs(err, "card "+ref)
		}
		if err := w.tx.DeleteCard(c.ID); err != nil {
			return err
		}
		w.emit("card.deleted", c.BoardID, nil, map[string]string{"id": c.Ref})
		return nil
	})
}

// mutateCard loads a card, applies fn, saves it and emits typ. Any agent action on a card
// means the agent is no longer waiting in the CLI, so it clears the attention flag.
func (s *Service) mutateCard(
	ctx context.Context,
	actor workflow.Actor,
	ref, typ string,
	fn func(w *writer, c *store.Card) error,
) (*store.Card, error) {
	var out *store.Card
	err := s.write(ctx, actor, func(w *writer) error {
		c, err := w.tx.CardByRef(ref)
		if err != nil {
			return notFoundAs(err, "card "+ref)
		}
		if err := fn(w, c); err != nil {
			return err
		}
		if actor == workflow.Agent {
			c.Attention = nil
		}
		c.UpdatedAt = w.now
		if err := w.tx.SaveCard(c); err != nil {
			return err
		}
		if out, err = reloadCard(w.tx, c.ID); err != nil {
			return err
		}
		w.emit(typ, c.BoardID, &c.ID, out)
		return nil
	})
	return out, err
}

// SetAttention marks that the agent waits for the user in the CLI.
func (s *Service) SetAttention(
	ctx context.Context,
	actor workflow.Actor,
	ref, message string,
) (*store.Card, error) {
	message = strings.TrimSpace(message)
	if message == "" {
		return nil, invalid("say what you are waiting for")
	}
	var out *store.Card
	err := s.write(ctx, actor, func(w *writer) error {
		c, err := w.tx.CardByRef(ref)
		if err != nil {
			return notFoundAs(err, "card "+ref)
		}
		already := c.Attention != nil
		c.Attention = &store.Attention{Message: message, Since: w.now}
		c.UpdatedAt = w.now
		if err := w.tx.SaveCard(c); err != nil {
			return err
		}
		if out, err = reloadCard(w.tx, c.ID); err != nil {
			return err
		}
		w.emit("attention.set", c.BoardID, &c.ID, out)
		if already {
			return nil // one notification per wait, however often the question is repeated
		}
		return w.notify(c, "attention", "is waiting for you: "+clip(message, 200))
	})
	return out, err
}

// ClearAttention removes the attention flag (agent: clear_attention, user: Dismiss).
func (s *Service) ClearAttention(
	ctx context.Context,
	actor workflow.Actor,
	ref string,
) (*store.Card, error) {
	var out *store.Card
	err := s.write(ctx, actor, func(w *writer) error {
		c, err := w.tx.CardByRef(ref)
		if err != nil {
			return notFoundAs(err, "card "+ref)
		}
		if c.Attention == nil {
			out, err = reloadCard(w.tx, c.ID)
			return err
		}
		c.Attention = nil
		c.UpdatedAt = w.now
		if err := w.tx.SaveCard(c); err != nil {
			return err
		}
		if out, err = reloadCard(w.tx, c.ID); err != nil {
			return err
		}
		w.emit("attention.cleared", c.BoardID, &c.ID, out)
		return nil
	})
	return out, err
}
