package service

import (
	"context"
	"strings"

	"nabakan/internal/store"
	"nabakan/internal/workflow"
)

// ChecklistPatch edits an item; nil fields stay as they are. Before moves the item in front
// of another item (0 = to the end) when Move is true.
type ChecklistPatch struct {
	Text   *string `json:"text"`
	Done   *bool   `json:"done"`
	Move   bool    `json:"move"`
	Before int64   `json:"before"`
}

// AddChecklistItems appends steps to a card's checklist.
func (s *Service) AddChecklistItems(ctx context.Context, actor workflow.Actor, ref string, texts []string) (*store.Card, error) {
	clean := make([]string, 0, len(texts))
	for _, t := range texts {
		if t = strings.TrimSpace(t); t != "" {
			if len(t) > 500 {
				return nil, invalid("a checklist item can be at most 500 characters")
			}
			clean = append(clean, t)
		}
	}
	if len(clean) == 0 {
		return nil, invalid("give at least one checklist item")
	}
	return s.mutateCard(ctx, actor, ref, "checklist.changed", func(w *writer, c *store.Card) error {
		for _, t := range clean {
			if err := w.tx.AddChecklistItem(&store.ChecklistItem{CardID: c.ID, Text: t, UpdatedBy: string(actor), UpdatedAt: w.now}); err != nil {
				return err
			}
		}
		return nil
	})
}

// UpdateChecklistItem edits, ticks or reorders one item.
func (s *Service) UpdateChecklistItem(ctx context.Context, actor workflow.Actor, id int64, p ChecklistPatch) (*store.Card, error) {
	ref, err := s.CardOfChecklistItem(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.mutateCard(ctx, actor, ref, "checklist.changed", func(w *writer, c *store.Card) error {
		item, err := w.tx.ChecklistItemByID(id)
		if err != nil {
			return notFoundAs(err, "checklist item")
		}
		if p.Text != nil {
			t := strings.TrimSpace(*p.Text)
			if t == "" || len(t) > 500 {
				return invalid("a checklist item must be 1 to 500 characters")
			}
			item.Text = t
		}
		if p.Done != nil {
			item.Done = *p.Done
		}
		if p.Move {
			if err := w.tx.LoadChecklist(c); err != nil {
				return err
			}
			if item.Position, err = checklistPosition(c.Checklist, id, p.Before); err != nil {
				return err
			}
		}
		item.UpdatedBy, item.UpdatedAt = string(actor), w.now
		return w.tx.SaveChecklistItem(item)
	})
}

// DeleteChecklistItem removes one item.
func (s *Service) DeleteChecklistItem(ctx context.Context, actor workflow.Actor, id int64) (*store.Card, error) {
	ref, err := s.CardOfChecklistItem(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.mutateCard(ctx, actor, ref, "checklist.changed", func(w *writer, c *store.Card) error {
		return w.tx.DeleteChecklistItem(id)
	})
}

// CardOfChecklistItem returns the ref of the card a checklist item belongs to.
func (s *Service) CardOfChecklistItem(ctx context.Context, id int64) (string, error) {
	var ref string
	err := s.read(ctx, func(tx *store.Tx) error {
		item, err := tx.ChecklistItemByID(id)
		if err != nil {
			return notFoundAs(err, "checklist item")
		}
		c, err := tx.CardByID(item.CardID)
		if err != nil {
			return err
		}
		ref = c.Ref
		return nil
	})
	return ref, err
}

func checklistPosition(items []store.ChecklistItem, id, before int64) (float64, error) {
	rest := make([]store.ChecklistItem, 0, len(items))
	for _, i := range items {
		if i.ID != id {
			rest = append(rest, i)
		}
	}
	if before == 0 {
		if len(rest) == 0 {
			return 1, nil
		}
		return rest[len(rest)-1].Position + 1, nil
	}
	for i, it := range rest {
		if it.ID == before {
			if i == 0 {
				return it.Position - 1, nil
			}
			return (rest[i-1].Position + it.Position) / 2, nil
		}
	}
	return 0, invalid("checklist item %d is not on this card", before)
}
