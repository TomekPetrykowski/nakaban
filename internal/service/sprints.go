package service

import (
	"context"
	"strings"
	"time"

	"nakaban/internal/store"
	"nakaban/internal/workflow"
)

// SprintInput starts or edits a sprint. Dates are YYYY-MM-DD or empty.
type SprintInput struct {
	Name     string `json:"name"`
	Goal     string `json:"goal"`
	StartsOn string `json:"startsOn"`
	EndsOn   string `json:"endsOn"`
}

// CloseInput closes a sprint: where each unfinished card goes ("next" or "backlog"), and
// optionally the next sprint to start.
type CloseInput struct {
	Decisions map[string]string `json:"decisions"`
	Next      *SprintInput      `json:"next"`
}

func (in SprintInput) validate() (name, goal string, starts, ends *string, err error) {
	name = strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return "", "", nil, nil, invalid("the sprint name must be 1 to 100 characters")
	}
	goal = strings.TrimSpace(in.Goal)
	if len(goal) > 1000 {
		return "", "", nil, nil, invalid("the goal can be at most 1000 characters")
	}
	parse := func(v, what string) (*string, error) {
		v = strings.TrimSpace(v)
		if v == "" {
			return nil, nil
		}
		if _, err := time.Parse("2006-01-02", v); err != nil {
			return nil, invalid("the %s date must look like 2026-12-31", what)
		}
		return &v, nil
	}
	if starts, err = parse(in.StartsOn, "start"); err != nil {
		return
	}
	if ends, err = parse(in.EndsOn, "end"); err != nil {
		return
	}
	if starts != nil && ends != nil && *ends < *starts {
		err = invalid("the end date is before the start date")
	}
	return
}

// StartSprint starts a sprint. The board must not have an active one. Work already outside
// the backlog that belongs to no sprint joins it.
func (s *Service) StartSprint(ctx context.Context, actor workflow.Actor, slug string, in SprintInput) (*store.Sprint, error) {
	if err := workflow.CanManageSprints(actor); err != nil {
		return nil, rule(err)
	}
	var sp *store.Sprint
	err := s.write(ctx, actor, func(w *writer) error {
		b, err := boardBySlug(w.tx, slug)
		if err != nil {
			return err
		}
		sp, err = startSprint(w, b, in)
		return err
	})
	return sp, err
}

func startSprint(w *writer, b *store.Board, in SprintInput) (*store.Sprint, error) {
	name, goal, starts, ends, err := in.validate()
	if err != nil {
		return nil, err
	}
	if active, err := w.tx.ActiveSprint(b.ID); err != nil {
		return nil, err
	} else if active != nil {
		return nil, conflict("%s is still active; close it before starting a new sprint", active.Name)
	}
	sp := &store.Sprint{BoardID: b.ID, Name: name, Goal: goal, StartsOn: starts, EndsOn: ends, StartedAt: w.now}
	if err := w.tx.CreateSprint(sp); err != nil {
		return nil, err
	}
	if err := w.tx.AdoptCards(b.ID, sp.ID); err != nil {
		return nil, err
	}
	w.emit("sprint.started", b.ID, nil, sp)
	return sp, nil
}

// UpdateSprint edits a sprint's name, goal and dates.
func (s *Service) UpdateSprint(ctx context.Context, actor workflow.Actor, id int64, in SprintInput) (*store.Sprint, error) {
	if err := workflow.CanManageSprints(actor); err != nil {
		return nil, rule(err)
	}
	name, goal, starts, ends, err := in.validate()
	if err != nil {
		return nil, err
	}
	var sp *store.Sprint
	err = s.write(ctx, actor, func(w *writer) error {
		var err error
		if sp, err = w.tx.SprintByID(id); err != nil {
			return notFoundAs(err, "sprint")
		}
		sp.Name, sp.Goal, sp.StartsOn, sp.EndsOn = name, goal, starts, ends
		if err := w.tx.UpdateSprint(sp); err != nil {
			return err
		}
		w.emit("sprint.updated", sp.BoardID, nil, sp)
		return nil
	})
	return sp, err
}

// CloseSprint closes the active sprint. Every unfinished card goes to the next sprint
// (keeping its status) or back to the backlog. Finished cards stay in the closed sprint.
func (s *Service) CloseSprint(ctx context.Context, actor workflow.Actor, id int64, in CloseInput) (*store.Sprint, error) {
	if err := workflow.CanManageSprints(actor); err != nil {
		return nil, rule(err)
	}
	var next *store.Sprint
	err := s.write(ctx, actor, func(w *writer) error {
		sp, err := w.tx.SprintByID(id)
		if err != nil {
			return notFoundAs(err, "sprint")
		}
		if sp.Status != "active" {
			return conflict("%s is already closed", sp.Name)
		}
		b, err := w.tx.BoardByID(sp.BoardID)
		if err != nil {
			return err
		}
		cards, err := w.tx.CardsInSprint(sp.ID)
		if err != nil {
			return err
		}
		var unfinished []*store.Card
		for _, c := range cards {
			if c.Status == string(workflow.Finished) {
				continue
			}
			unfinished = append(unfinished, c)
			switch d := in.Decisions[c.Ref]; d {
			case "next":
				if in.Next == nil {
					return invalid("%s cannot go to the next sprint because no next sprint is started", c.Ref)
				}
			case "backlog":
			default:
				return invalid("choose where %s goes: next or backlog", c.Ref)
			}
		}

		if err := w.tx.CloseSprint(sp.ID, w.now); err != nil {
			return err
		}
		sp.Status, sp.ClosedAt = "closed", &w.now
		w.emit("sprint.closed", b.ID, nil, sp)

		if in.Next != nil {
			if next, err = startSprint(w, b, *in.Next); err != nil {
				return err
			}
		}
		for _, c := range unfinished {
			if in.Decisions[c.Ref] == "next" {
				c.SprintID = &next.ID
			} else {
				if err := placeCard(w, c, workflow.Backlog, ""); err != nil {
					return err
				}
			}
			c.UpdatedAt = w.now
			if err := w.tx.SaveCard(c); err != nil {
				return err
			}
			moved, err := reloadCard(w.tx, c.ID)
			if err != nil {
				return err
			}
			w.emit("card.moved", b.ID, &c.ID, moved)
		}
		return nil
	})
	return next, err
}
