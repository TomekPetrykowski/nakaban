package service

import (
	"context"
	"testing"

	"nakaban/internal/events"
	"nakaban/internal/store"
	"nakaban/internal/workflow"
)

const (
	user  = workflow.User
	agent = workflow.Agent
)

func newService(t *testing.T) *Service {
	t.Helper()
	db, err := store.Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return New(db, events.NewHub(), t.TempDir())
}

func must[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func wantKind(t *testing.T, err error, k Kind) {
	t.Helper()
	if KindOf(err) != k {
		t.Fatalf("got error %v (kind %d), want kind %d", err, KindOf(err), k)
	}
}

func setup(t *testing.T) (*Service, context.Context) {
	s := newService(t)
	ctx := context.Background()
	must[*store.Board](
		t,
	)(
		s.CreateBoard(ctx, user, BoardInput{Name: "nakaban", Slug: "nakaban", Key: "AK"}),
	)
	return s, ctx
}

func TestBoards(t *testing.T) {
	s, ctx := setup(t)

	_, err := s.CreateBoard(ctx, user, BoardInput{Name: "Other", Slug: "nakaban", Key: "OT"})
	wantKind(t, err, Conflict)
	_, err = s.CreateBoard(ctx, user, BoardInput{Name: "Other", Slug: "other", Key: "AK"})
	wantKind(t, err, Conflict)
	_, err = s.CreateBoard(ctx, user, BoardInput{Name: "Bad", Slug: "Bad Slug", Key: "BS"})
	wantKind(t, err, Invalid)
	_, err = s.CreateBoard(ctx, agent, BoardInput{Name: "x", Slug: "x", Key: "X"})
	wantKind(t, err, Rule)

	list := must[[]BoardSummary](t)(s.ListBoards(ctx))
	if len(list) != 1 || list[0].Slug != "nakaban" {
		t.Fatalf("boards: %+v", list)
	}

	if err := s.ArchiveBoard(ctx, user, "nakaban"); err != nil {
		t.Fatal(err)
	}
	_, err = s.GetBoard(ctx, "nakaban", nil)
	wantKind(t, err, NotFound)
}

func TestCardLifecycle(t *testing.T) {
	s, ctx := setup(t)
	mc := must[*store.Card](t)

	// The agent proposes work in the backlog only.
	_, err := s.CreateCard(ctx, agent, "nakaban", CardInput{Title: "x", Status: "todo"})
	wantKind(t, err, Rule)
	c := mc(
		s.CreateCard(
			ctx,
			agent,
			"nakaban",
			CardInput{Title: "  SSE   stream ", Checklist: []string{"hub", "", "replay"}},
		),
	)
	if c.Ref != "AK-1" || c.Title != "SSE stream" || c.Status != "backlog" ||
		c.CreatedBy != "agent" ||
		len(c.Checklist) != 2 {
		t.Fatalf("created: %+v", c)
	}

	// Only the user approves it.
	_, err = s.MoveCard(ctx, agent, "AK-1", "todo", "")
	wantKind(t, err, Rule)
	mc(s.MoveCard(ctx, user, "AK-1", "todo", ""))

	// The agent works on it and asks something; any later action clears the comment.
	c = mc(s.MoveCard(ctx, agent, "AK-1", "in-progress", ""))
	if c.StartedAt == nil {
		t.Fatal("startedAt not set")
	}
	c = mc(s.SetAttention(ctx, agent, "AK-1", "Replay all events?"))
	if c.Attention == nil || c.Attention.Message != "Replay all events?" {
		t.Fatalf("attention: %+v", c.Attention)
	}
	c = mc(s.UpdateChecklistItem(ctx, agent, c.Checklist[0].ID, ChecklistPatch{Done: ptr(true)}))
	if c.Attention != nil || !c.Checklist[0].Done {
		t.Fatalf("after checklist: attention=%+v done=%v", c.Attention, c.Checklist[0].Done)
	}

	// Submit; the agent cannot finish it nor take it back without comments.
	c = mc(s.MoveCard(ctx, agent, "AK-1", "accepting", ""))
	if c.ReviewRound != 1 || c.ReviewState != "pending" || c.SubmittedAt == nil {
		t.Fatalf("submitted: %+v", c)
	}
	_, err = s.MoveCard(ctx, agent, "AK-1", "finished", "")
	wantKind(t, err, Rule)
	_, err = s.MoveCard(ctx, agent, "AK-1", "in-progress", "")
	wantKind(t, err, Rule)

	// The user accepts through a review, not a plain move.
	_, err = s.MoveCard(ctx, user, "AK-1", "finished", "")
	wantKind(t, err, Rule)

	// Users may move anywhere else, e.g. reopen into the backlog.
	c = mc(s.MoveCard(ctx, user, "AK-1", "backlog", ""))
	if c.Status != "backlog" {
		t.Fatalf("status %s", c.Status)
	}

	if err := s.DeleteCard(ctx, agent, "AK-1"); KindOf(err) != Rule {
		t.Fatalf("agent deleted a card: %v", err)
	}
	if err := s.DeleteCard(ctx, user, "AK-1"); err != nil {
		t.Fatal(err)
	}
	_, err = s.GetCard(ctx, "AK-1")
	wantKind(t, err, NotFound)
}

func TestPositions(t *testing.T) {
	s, ctx := setup(t)
	for _, title := range []string{"a", "b", "c"} {
		must[*store.Card](
			t,
		)(
			s.CreateCard(ctx, user, "nakaban", CardInput{Title: title, Status: "todo"}),
		)
	}
	order := func() string {
		v := must[*BoardView](t)(s.GetBoard(ctx, "nakaban", nil))
		out := ""
		for _, c := range v.Cards {
			out += c.Title
		}
		return out
	}
	if got := order(); got != "abc" {
		t.Fatalf("order %s", got)
	}
	must[*store.Card](t)(s.MoveCard(ctx, user, "AK-3", "todo", "AK-1")) // c before a
	if got := order(); got != "cab" {
		t.Fatalf("after moving c first: %s", got)
	}
	must[*store.Card](t)(s.MoveCard(ctx, user, "AK-1", "todo", "AK-2")) // a before b (no-op)
	must[*store.Card](t)(s.MoveCard(ctx, user, "AK-3", "todo", ""))     // c to the end
	if got := order(); got != "abc" {
		t.Fatalf("after moving c last: %s", got)
	}
	_, err := s.MoveCard(ctx, user, "AK-1", "todo", "XX-9")
	wantKind(t, err, Invalid)
}

func TestSprints(t *testing.T) {
	s, ctx := setup(t)
	mc := must[*store.Card](t)
	ms := must[*store.Sprint](t)

	mc(
		s.CreateCard(
			ctx,
			user,
			"nakaban",
			CardInput{Title: "in progress before sprints", Status: "in-progress"},
		),
	) // AK-1
	mc(
		s.CreateCard(ctx, user, "nakaban", CardInput{Title: "idea"}),
	) // AK-2

	_, err := s.StartSprint(ctx, agent, "nakaban", SprintInput{Name: "S1"})
	wantKind(t, err, Rule)
	_, err = s.StartSprint(
		ctx,
		user,
		"nakaban",
		SprintInput{Name: "S1", StartsOn: "2026-12-10", EndsOn: "2026-12-01"},
	)
	wantKind(t, err, Invalid)
	s1 := ms(
		s.StartSprint(
			ctx,
			user,
			"nakaban",
			SprintInput{Name: "S1", Goal: "ship it", EndsOn: "2026-12-20"},
		),
	)
	_, err = s.StartSprint(ctx, user, "nakaban", SprintInput{Name: "S2"})
	wantKind(t, err, Conflict)

	// Existing work joins the sprint; the backlog stays out of it.
	if c := mc(s.GetCard(ctx, "AK-1")); c.SprintID == nil || *c.SprintID != s1.ID {
		t.Fatalf("AK-1 not adopted: %+v", c.SprintID)
	}
	if c := mc(s.GetCard(ctx, "AK-2")); c.SprintID != nil {
		t.Fatal("backlog card joined the sprint")
	}
	// Leaving the backlog joins the active sprint.
	if c := mc(s.MoveCard(ctx, user, "AK-2", "todo", "")); c.SprintID == nil ||
		*c.SprintID != s1.ID {
		t.Fatal("AK-2 did not join the sprint")
	}
	if c := mc(s.CreateCard(ctx, user, "nakaban", CardInput{Title: "done", Status: "finished"})); c.FinishedAt == nil { // AK-3
		t.Fatal("finishedAt not stored on create")
	}

	// Closing: every unfinished card needs a decision.
	_, err = s.CloseSprint(
		ctx,
		user,
		s1.ID,
		CloseInput{Decisions: map[string]string{"AK-1": "next"}, Next: &SprintInput{Name: "S2"}},
	)
	wantKind(t, err, Invalid)
	_, err = s.CloseSprint(
		ctx,
		user,
		s1.ID,
		CloseInput{Decisions: map[string]string{"AK-1": "next", "AK-2": "backlog"}},
	)
	wantKind(t, err, Invalid) // "next" without a next sprint

	s2 := ms(s.CloseSprint(ctx, user, s1.ID, CloseInput{
		Decisions: map[string]string{"AK-1": "next", "AK-2": "backlog"},
		Next:      &SprintInput{Name: "S2"},
	}))
	if c := mc(s.GetCard(ctx, "AK-1")); c.Status != "in-progress" || c.SprintID == nil ||
		*c.SprintID != s2.ID {
		t.Fatalf("AK-1 after close: %s %v", c.Status, c.SprintID)
	}
	if c := mc(s.GetCard(ctx, "AK-2")); c.Status != "backlog" || c.SprintID != nil {
		t.Fatalf("AK-2 after close: %s %v", c.Status, c.SprintID)
	}
	if c := mc(s.GetCard(ctx, "AK-3")); c.SprintID == nil || *c.SprintID != s1.ID {
		t.Fatal("finished card left the closed sprint")
	}

	// Board view: current work shows backlog + S2; history shows S1 without the backlog.
	v := must[*BoardView](t)(s.GetBoard(ctx, "nakaban", nil))
	if v.Viewing == nil || v.Viewing.ID != s2.ID || len(v.Cards) != 2 || len(v.Sprints) != 2 {
		t.Fatalf(
			"current view: viewing=%+v cards=%d sprints=%d",
			v.Viewing,
			len(v.Cards),
			len(v.Sprints),
		)
	}
	h := must[*BoardView](t)(s.GetBoard(ctx, "nakaban", &s1.ID))
	if len(h.Cards) != 1 || h.Cards[0].Ref != "AK-3" {
		t.Fatalf("history view: %d cards", len(h.Cards))
	}
}

func TestEventsArePublished(t *testing.T) {
	s, ctx := setup(t)
	sub := s.Hub().Subscribe(nil)
	defer sub.Close()
	must[*store.Card](t)(s.CreateCard(ctx, user, "nakaban", CardInput{Title: "x"}))
	select {
	case e := <-sub.C:
		if e.Type != "card.created" || e.Actor != "user" || e.ID == 0 || e.Board != "nakaban" {
			t.Fatalf("event %+v", e)
		}
	default:
		t.Fatal("no event published")
	}
	stored := must[[]*store.Event](t)(s.EventsAfter(ctx, 0, nil, 10))
	if len(stored) != 2 { // board.created + card.created
		t.Fatalf("stored %d events", len(stored))
	}
}

func ptr[T any](v T) *T { return &v }
