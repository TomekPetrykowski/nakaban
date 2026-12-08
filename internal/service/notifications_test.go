package service

import (
	"testing"

	"nabakan/internal/store"
)

func TestNotifications(t *testing.T) {
	s, ctx := setup(t)
	mc := must[*store.Card](t)
	list := func(unread bool) []*store.Notification {
		t.Helper()
		return must[[]*store.Notification](t)(s.ListNotifications(ctx, unread))
	}

	// The user's own actions never notify.
	mc(s.CreateCard(ctx, user, "nabakan", CardInput{Title: "by user", Status: "todo"})) // AK-1
	if n := list(false); len(n) != 0 {
		t.Fatalf("user action notified: %+v", n[0])
	}

	mc(s.CreateCard(ctx, agent, "nabakan", CardInput{Title: "by agent"})) // AK-2
	mc(s.MoveCard(ctx, agent, "AK-1", "in-progress", ""))
	mc(s.SetAttention(ctx, agent, "AK-1", "Which   provider?"))
	mc(s.SetAttention(ctx, agent, "AK-1", "Still waiting")) // same wait: no second notification
	mc(s.SubmitForReview(ctx, agent, "AK-1", "done"))
	mc(s.SubmitReview(ctx, user, "AK-1", ReviewInput{Verdict: "comment", Comments: []string{"fix"}}))
	mc(s.MoveCard(ctx, agent, "AK-1", "in-progress", ""))
	mc(s.ReplyToThread(ctx, agent, 1, "fixed"))

	got := list(false)
	kinds := ""
	for i := len(got) - 1; i >= 0; i-- {
		kinds += got[i].Kind + " "
	}
	if kinds != "created attention review taken-back reply " {
		t.Fatalf("kinds: %s", kinds)
	}
	if got[3].Text != "is waiting for you: Which provider?" || got[3].Card != "AK-1" || got[3].Board != "nabakan" {
		t.Fatalf("attention notification: %+v", got[3])
	}
	if got[1].Text != "was taken back by the agent to address 1 review comment" {
		t.Fatalf("taken back text: %q", got[1].Text)
	}

	if err := s.MarkNotificationRead(ctx, got[0].ID); err != nil {
		t.Fatal(err)
	}
	if n := len(list(true)); n != 4 {
		t.Fatalf("%d unread after reading one", n)
	}
	wantKind(t, s.MarkNotificationRead(ctx, 999), NotFound)
	if err := s.MarkAllNotificationsRead(ctx); err != nil {
		t.Fatal(err)
	}
	if n := len(list(true)); n != 0 {
		t.Fatalf("%d unread after reading all", n)
	}
}

func TestHooks(t *testing.T) {
	s, ctx := setup(t)
	mc := must[*store.Card](t)

	// Nothing in progress: the hook is a quiet no-op.
	if c, err := s.HookAttention(ctx, "nabakan", ""); err != nil || c != nil {
		t.Fatalf("no work: %v %v", c, err)
	}
	_, err := s.HookAttention(ctx, "nope", "")
	wantKind(t, err, NotFound)

	mc(s.CreateCard(ctx, user, "nabakan", CardInput{Title: "older", Status: "in-progress"}))
	mc(s.CreateCard(ctx, user, "nabakan", CardInput{Title: "newer", Status: "in-progress"}))
	mc(s.UpdateCard(ctx, user, "AK-2", CardPatch{Title: ptr("newest change")}))

	c, err := s.HookAttention(ctx, "nabakan", "")
	if err != nil || c == nil || c.Ref != "AK-2" || c.Attention.Message != DefaultHookMessage {
		t.Fatalf("hook picked %+v, %v", c, err)
	}
	if n := must[[]*store.Notification](t)(s.ListNotifications(ctx, true)); len(n) != 1 || n[0].Kind != "attention" {
		t.Fatalf("hook notification: %+v", n)
	}

	n, err := s.HookClear(ctx, "nabakan")
	if err != nil || n != 1 {
		t.Fatalf("clear: %d %v", n, err)
	}
	if c := mc(s.GetCard(ctx, "AK-2")); c.Attention != nil {
		t.Fatal("attention not cleared")
	}
}
