package service

import (
	"testing"

	"nakaban/internal/store"
)

func TestReviewFlow(t *testing.T) {
	s, ctx := setup(t)
	mc := must[*store.Card](t)

	mc(s.CreateCard(ctx, user, "nakaban", CardInput{Title: "Login page", Status: "todo"}))
	mc(s.MoveCard(ctx, agent, "AK-1", "in-progress", ""))

	// Reviews exist only in accepting.
	_, err := s.SubmitReview(ctx, user, "AK-1", ReviewInput{Verdict: "comment", Body: "early"})
	wantKind(t, err, Rule)

	c := mc(s.SubmitForReview(ctx, agent, "AK-1", "Form and validation done."))
	if c.ReviewRound != 1 || len(c.Timeline) != 1 || c.Timeline[0].Type != "submission" ||
		c.Timeline[0].Author != "agent" ||
		c.Timeline[0].Body != "Form and validation done." {
		t.Fatalf("submission: %+v", c.Timeline)
	}

	// Validation of each verdict.
	_, err = s.SubmitReview(ctx, user, "AK-1", ReviewInput{Verdict: "request_changes"})
	wantKind(t, err, Rule)
	_, err = s.SubmitReview(ctx, user, "AK-1", ReviewInput{Verdict: "comment"})
	wantKind(t, err, Rule)
	_, err = s.SubmitReview(
		ctx,
		user,
		"AK-1",
		ReviewInput{Verdict: "accept", Comments: []string{"x"}},
	)
	wantKind(t, err, Invalid)
	_, err = s.SubmitReview(ctx, user, "AK-1", ReviewInput{Verdict: "maybe"})
	wantKind(t, err, Invalid)
	_, err = s.SubmitReview(ctx, agent, "AK-1", ReviewInput{Verdict: "accept"})
	wantKind(t, err, Rule)

	// The user comments without changing the status; the agent cannot take it back without comments...
	c = mc(
		s.SubmitReview(
			ctx,
			user,
			"AK-1",
			ReviewInput{
				Verdict:  "comment",
				Body:     "Nice.",
				Comments: []string{"Button misaligned", "  ", "Typo in label"},
			},
		),
	)
	if c.Status != "accepting" || c.OpenThreads != 2 {
		t.Fatalf("after comment: %s, %d open", c.Status, c.OpenThreads)
	}
	review := c.Timeline[1]
	if review.Type != "review" || review.Verdict != "comment" || len(review.Threads) != 2 {
		t.Fatalf("review entry: %+v", review)
	}
	th1, th2 := review.Threads[0].ID, review.Threads[1].ID

	// ...and accepting is blocked while threads are open.
	_, err = s.SubmitReview(ctx, user, "AK-1", ReviewInput{Verdict: "accept"})
	wantKind(t, err, Rule)

	// The agent takes the card back on its own, answers and resubmits.
	c = mc(s.MoveCard(ctx, agent, "AK-1", "in-progress", ""))
	if c.ReviewState != "changes_requested" || c.Timeline[len(c.Timeline)-1].Type != "taken-back" {
		t.Fatalf("take back: %s %+v", c.ReviewState, c.Timeline[len(c.Timeline)-1])
	}
	mc(s.ReplyToThread(ctx, agent, th1, "Fixed in the grid."))
	_, err = s.ResolveThread(ctx, agent, th1)
	wantKind(t, err, Rule)
	c = mc(s.SubmitForReview(ctx, agent, "AK-1", "Round two."))
	if c.ReviewRound != 2 || c.ReviewState != "pending" {
		t.Fatalf("resubmit: round %d state %s", c.ReviewRound, c.ReviewState)
	}

	// The user resolves both threads (a resolved thread stays closed) and accepts.
	mc(s.ResolveThread(ctx, user, th1))
	_, err = s.ResolveThread(ctx, user, th1)
	wantKind(t, err, Conflict)
	_, err = s.ReplyToThread(ctx, user, th1, "one more thing")
	wantKind(t, err, Rule)
	mc(s.ResolveThread(ctx, user, th2))

	c = mc(s.SubmitReview(ctx, user, "AK-1", ReviewInput{Verdict: "accept", Body: "Ship it"}))
	if c.Status != "finished" || c.ReviewState != "accepted" || c.FinishedAt == nil ||
		c.OpenThreads != 0 {
		t.Fatalf("accepted: %+v", c)
	}
	if got := c.Timeline[1].Threads[0].Replies; len(got) != 1 || got[0].Author != "agent" {
		t.Fatalf("replies: %+v", got)
	}
	if len(c.Timeline) != 5 { // submission, review, taken-back, submission, review
		t.Fatalf("timeline has %d entries", len(c.Timeline))
	}
}

func TestRequestChanges(t *testing.T) {
	s, ctx := setup(t)
	mc := must[*store.Card](t)
	mc(s.CreateCard(ctx, user, "nakaban", CardInput{Title: "x", Status: "in-progress"}))
	mc(s.MoveCard(ctx, user, "AK-1", "accepting", ""))
	c := mc(
		s.SubmitReview(
			ctx,
			user,
			"AK-1",
			ReviewInput{Verdict: "request_changes", Comments: []string{"Add tests"}},
		),
	)
	if c.Status != "in-progress" || c.ReviewState != "changes_requested" || c.OpenThreads != 1 {
		t.Fatalf("request changes: %s %s %d", c.Status, c.ReviewState, c.OpenThreads)
	}
	if c.Timeline[0].Author != "user" {
		t.Fatalf("submission author %s", c.Timeline[0].Author)
	}
}

func TestCreateInAccepting(t *testing.T) {
	s, ctx := setup(t)
	c := must[*store.Card](
		t,
	)(
		s.CreateCard(ctx, user, "nakaban", CardInput{Title: "x", Status: "accepting"}),
	)
	if c.ReviewRound != 1 || c.ReviewState != "pending" || len(c.Timeline) != 1 ||
		c.Timeline[0].Type != "submission" {
		t.Fatalf("created in accepting: round %d, timeline %+v", c.ReviewRound, c.Timeline)
	}
}

func TestComments(t *testing.T) {
	s, ctx := setup(t)
	mc := must[*store.Card](t)
	mc(s.CreateCard(ctx, agent, "nakaban", CardInput{Title: "Backups"}))

	// The agent asks on a card still in the backlog.
	c, qid, err := s.AddComment(ctx, agent, "AK-1", "Which bucket should I use?")
	if err != nil || c.OpenComments != 1 || len(c.Comments) != 1 ||
		c.Comments[0].Author != "agent" {
		t.Fatalf("ask: %+v %v", c, err)
	}
	if c.OpenThreads != 0 {
		t.Fatal("a comment counted as a review comment")
	}
	if n := must[[]*store.Notification](t)(s.ListNotifications(ctx, true)); len(n) != 2 ||
		n[0].Kind != "comment" {
		t.Fatalf("comment notification: %+v", n)
	}
	_, _, err = s.AddComment(ctx, agent, "AK-1", "  ")
	wantKind(t, err, Invalid)

	// The user answers; the agent cannot resolve, the user can.
	c = mc(s.ReplyToThread(ctx, user, qid, "Use eu-central."))
	if len(c.Comments[0].Replies) != 1 {
		t.Fatalf("reply missing: %+v", c.Comments[0])
	}
	_, err = s.ResolveThread(ctx, agent, qid)
	wantKind(t, err, Rule)

	// An open comment blocks Accept, and does not let the agent take the card back.
	mc(s.MoveCard(ctx, user, "AK-1", "accepting", ""))
	_, err = s.MoveCard(ctx, agent, "AK-1", "in-progress", "")
	wantKind(t, err, Rule)
	_, err = s.SubmitReview(ctx, user, "AK-1", ReviewInput{Verdict: "accept"})
	wantKind(t, err, Rule)

	c = mc(s.ResolveThread(ctx, user, qid))
	if c.OpenComments != 0 || c.Comments[0].ResolvedAt == nil {
		t.Fatalf("resolve: %+v", c)
	}
	_, err = s.ReplyToThread(ctx, agent, qid, "more")
	wantKind(t, err, Rule)
	c = mc(s.SubmitReview(ctx, user, "AK-1", ReviewInput{Verdict: "accept"}))
	if c.Status != "finished" {
		t.Fatalf("accept: %s", c.Status)
	}
	_, _, err = s.AddComment(ctx, user, "AK-1", "Late thought")
	wantKind(t, err, Rule)
}
