package service

import (
	"context"
	"strings"

	"nakaban/internal/store"
	"nakaban/internal/workflow"
)

// Review verdicts.
const (
	VerdictComment        = "comment"
	VerdictRequestChanges = "request_changes"
	VerdictAccept         = "accept"
)

// ReviewInput is the user's review of a card in accepting. Each comment starts a thread.
type ReviewInput struct {
	Verdict  string   `json:"verdict"`
	Body     string   `json:"body"`
	Comments []string `json:"comments"`
}

const maxReviewText = 20000

// SubmitReview records a review. request_changes sends the card back to in progress;
// accept finishes it (only with no open threads).
func (s *Service) SubmitReview(
	ctx context.Context,
	actor workflow.Actor,
	ref string,
	in ReviewInput,
) (*store.Card, error) {
	body := strings.TrimSpace(in.Body)
	var comments []string
	for _, c := range in.Comments {
		if c = strings.TrimSpace(c); c != "" {
			comments = append(comments, c)
		}
	}
	if len(body) > maxReviewText {
		return nil, invalid("the review summary is too long")
	}
	for _, c := range comments {
		if len(c) > maxReviewText {
			return nil, invalid("a comment is too long")
		}
	}
	return s.mutateCard(ctx, actor, ref, "review.submitted", func(w *writer, c *store.Card) error {
		status := workflow.Status(c.Status)
		var err error
		switch in.Verdict {
		case VerdictComment:
			err = workflow.CanComment(actor, status, body, len(comments))
		case VerdictRequestChanges:
			err = workflow.CanRequestChanges(actor, status, len(comments))
		case VerdictAccept:
			if len(comments) > 0 {
				return invalid(
					"accepting closes the card, so new comments would never be answered; remove them or choose another verdict",
				)
			}
			err = workflow.CanAccept(
				actor,
				status,
				workflow.Facts{OpenThreads: c.OpenThreads, OpenComments: c.OpenComments},
			)
		default:
			return invalid("the verdict must be comment, request_changes or accept")
		}
		if err != nil {
			return rule(err)
		}

		reviewID, err := w.tx.InsertTimeline(
			c.ID,
			"review",
			string(actor),
			in.Verdict,
			body,
			c.ReviewRound,
			w.now,
		)
		if err != nil {
			return err
		}
		for _, text := range comments {
			if _, err := w.tx.InsertThread(c.ID, reviewID, string(actor), text, w.now); err != nil {
				return err
			}
		}

		switch in.Verdict {
		case VerdictRequestChanges:
			// placeCard marks the card changes_requested.
			return placeCard(w, c, workflow.InProgress, "")
		case VerdictAccept:
			if err := placeCard(w, c, workflow.Finished, ""); err != nil {
				return err
			}
			c.ReviewState = "accepted"
		}
		return nil
	})
}

// ReplyToThread answers a review thread. Both the user and the agent reply; resolved threads
// are closed.
func (s *Service) ReplyToThread(
	ctx context.Context,
	actor workflow.Actor,
	threadID int64,
	body string,
) (*store.Card, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil, invalid("the reply is empty")
	}
	if len(body) > maxReviewText {
		return nil, invalid("the reply is too long")
	}
	ref, err := s.CardOfThread(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return s.mutateCard(ctx, actor, ref, "comment.added", func(w *writer, c *store.Card) error {
		th, err := w.tx.ThreadByID(threadID)
		if err != nil {
			return notFoundAs(err, "thread")
		}
		if th.ResolvedAt != nil {
			return &Error{
				Kind:    Rule,
				Message: "this thread is resolved and cannot be reopened; start a new question or review comment",
			}
		}
		if err := w.tx.InsertReply(c.ID, threadID, string(actor), body, w.now); err != nil {
			return err
		}
		return w.notify(c, "reply", "has a new reply from the agent: "+clip(body, 120))
	})
}

// ResolveThread closes a review thread. Only the user resolves, and it cannot be reopened.
func (s *Service) ResolveThread(
	ctx context.Context,
	actor workflow.Actor,
	threadID int64,
) (*store.Card, error) {
	if err := workflow.CanResolve(actor); err != nil {
		return nil, rule(err)
	}
	ref, err := s.CardOfThread(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return s.mutateCard(ctx, actor, ref, "thread.resolved", func(w *writer, c *store.Card) error {
		th, err := w.tx.ThreadByID(threadID)
		if err != nil {
			return notFoundAs(err, "thread")
		}
		if th.ResolvedAt != nil {
			return conflict("this thread is already resolved")
		}
		return w.tx.ResolveThread(threadID, w.now)
	})
}

// AddComment starts a thread outside the review: the agent asks before or during the work,
// or the user comments on a card in any state but finished. The other side replies in it and
// only the user resolves it.
func (s *Service) AddComment(
	ctx context.Context,
	actor workflow.Actor,
	ref, body string,
) (*store.Card, int64, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil, 0, invalid("the comment is empty")
	}
	if len(body) > maxReviewText {
		return nil, 0, invalid("the comment is too long")
	}
	var id int64
	c, err := s.mutateCard(ctx, actor, ref, "comment.added", func(w *writer, c *store.Card) error {
		if err := workflow.CanAsk(actor, workflow.Status(c.Status)); err != nil {
			return rule(err)
		}
		var err error
		if id, err = w.tx.InsertComment(c.ID, string(actor), body, w.now); err != nil {
			return err
		}
		return w.notify(c, "comment", "has a comment from the agent: "+clip(body, 120))
	})
	return c, id, err
}

// CardOfThread returns the ref of the card a thread belongs to.
func (s *Service) CardOfThread(ctx context.Context, threadID int64) (string, error) {
	var ref string
	err := s.read(ctx, func(tx *store.Tx) error {
		th, err := tx.ThreadByID(threadID)
		if err != nil {
			return notFoundAs(err, "thread")
		}
		c, err := tx.CardByID(th.CardID)
		if err != nil {
			return err
		}
		ref = c.Ref
		return nil
	})
	return ref, err
}
