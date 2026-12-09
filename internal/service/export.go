package service

import (
	"context"

	"nakaban/internal/store"
)

// Snapshot is everything about a board, for exports.
type Snapshot struct {
	Board   *store.Board
	Sprints []*store.Sprint
	Cards   []*store.Card
}

// Snapshot reads a whole board: all sprints and every card with its details.
func (s *Service) Snapshot(ctx context.Context, slug string) (*Snapshot, error) {
	var snap Snapshot
	err := s.read(ctx, func(tx *store.Tx) error {
		b, err := boardBySlug(tx, slug)
		if err != nil {
			return err
		}
		snap.Board = b
		if snap.Sprints, err = tx.ListSprints(b.ID); err != nil {
			return err
		}
		snap.Cards, err = tx.AllCards(b.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &snap, nil
}
