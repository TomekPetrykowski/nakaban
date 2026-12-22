// Package workflow holds every rule about who may move a card where. It is pure logic with no
// I/O; the service layer gathers the facts (open review threads, new comments) and asks here.
// The rules are the table in AGENTS.md; change both together, plus workflow_test.go.
package workflow

import "fmt"

// Status is a card's column.
type Status string

const (
	Backlog    Status = "backlog"
	Todo       Status = "todo"
	InProgress Status = "in-progress"
	Accepting  Status = "accepting"
	Finished   Status = "finished"
)

// Statuses lists the columns in board order.
var Statuses = []Status{Backlog, Todo, InProgress, Accepting, Finished}

// Valid reports whether s is one of the five statuses.
func (s Status) Valid() bool {
	for _, v := range Statuses {
		if s == v {
			return true
		}
	}
	return false
}

// Actor is who performs an action.
type Actor string

const (
	User  Actor = "user"
	Agent Actor = "agent"
)

// Error is a rule violation. Message is written for the actor: the agent reads it in an MCP
// tool error and should know what to do instead.
type Error struct {
	Message string
}

func (e *Error) Error() string { return e.Message }

func deny(format string, args ...any) error {
	return &Error{Message: fmt.Sprintf(format, args...)}
}

// Facts are what the rules need to know about a card beyond its status.
type Facts struct {
	// OpenThreads is the number of unresolved review comments.
	OpenThreads int
	// OpenComments is the number of unresolved comments (threads outside the review).
	OpenComments int
}

// CanCreate checks creating a card in status.
func CanCreate(actor Actor, status Status) error {
	if !status.Valid() {
		return deny("unknown status %q", status)
	}
	if actor == Agent && status != Backlog {
		return deny(
			"agents create cards in the backlog only; the user moves them to todo when the work is approved",
		)
	}
	return nil
}

// CanMove checks a plain move (drag and drop, or an agent tool) from one column to another.
// Moving within the same column (reordering) is always allowed.
//
// Two moves out of accepting are never plain moves for the user: accepting → finished is the
// Accept review and accepting → in-progress is the Request changes review (see CanAccept,
// CanRequestChanges). For the agent, accepting → in-progress is "take back for changes".
func CanMove(actor Actor, from, to Status, f Facts) error {
	if !from.Valid() || !to.Valid() {
		return deny("unknown status")
	}
	if from == to {
		return nil
	}
	switch actor {
	case Agent:
		return agentMove(from, to, f)
	case User:
		return userMove(from, to)
	}
	return deny("unknown actor %q", actor)
}

func agentMove(from, to Status, f Facts) error {
	switch {
	case from == Todo && to == InProgress:
		return nil
	case from == InProgress && to == Todo:
		return nil
	case from == InProgress && to == Accepting:
		return nil
	case from == Accepting && to == InProgress:
		if f.OpenThreads == 0 {
			return deny(
				"a card can be taken back from accepting only when it has open review comments; there are none, so wait for the user's review",
			)
		}
		return nil
	case to == Finished:
		return deny(
			"only the user can accept a card and move it to finished; submit it for review instead",
		)
	case from == Backlog && to == Todo:
		return deny(
			"only the user moves cards from the backlog to todo; that is how work gets approved",
		)
	case from == Backlog:
		return deny(
			"cards in the backlog are not approved yet; ask the user to move the card to todo",
		)
	case to == Backlog:
		return deny(
			"agents cannot move cards back to the backlog; release the card to todo instead",
		)
	case from == Finished:
		return deny("finished cards are closed; propose a new card in the backlog instead")
	case from == Todo && to == Accepting:
		return deny("start the card first, then submit it for review")
	case from == Accepting && to == Todo:
		return deny("a card in accepting waits for the user's review")
	}
	return deny("agents cannot move a card from %s to %s", from, to)
}

func userMove(from, to Status) error {
	if from == Accepting && to == Finished {
		return deny("accept the card through a review")
	}
	if from == Accepting && to == InProgress {
		return deny("request changes through a review with at least one comment")
	}
	return nil
}

// CanAccept checks the user's Accept review.
func CanAccept(actor Actor, status Status, f Facts) error {
	if actor != User {
		return deny("only the user can accept a card")
	}
	if status != Accepting {
		return deny("only cards in accepting can be accepted")
	}
	if f.OpenThreads > 0 {
		return deny(
			"resolve the %d open %s before accepting",
			f.OpenThreads,
			plural(f.OpenThreads, "comment", "comments"),
		)
	}
	if f.OpenComments > 0 {
		return deny(
			"resolve the %d open %s before accepting",
			f.OpenComments,
			plural(f.OpenComments, "comment", "comments"),
		)
	}
	return nil
}

// CanAsk checks starting a comment: a thread outside the review, for either side, on any
// card that is not finished.
func CanAsk(actor Actor, status Status) error {
	if !status.Valid() {
		return deny("unknown status %q", status)
	}
	if status == Finished {
		return deny("the card is finished; create a new card for follow-up work")
	}
	return nil
}

// CanRequestChanges checks the user's Request changes review with newComments threads.
func CanRequestChanges(actor Actor, status Status, newComments int) error {
	if actor != User {
		return deny("only the user can request changes")
	}
	if status != Accepting {
		return deny("changes can be requested only on cards in accepting")
	}
	if newComments == 0 {
		return deny("add at least one comment that says what to change")
	}
	return nil
}

// CanComment checks a review that only comments: allowed on cards in accepting.
func CanComment(actor Actor, status Status, body string, newComments int) error {
	if actor != User {
		return deny("only the user writes reviews; reply to the comment threads instead")
	}
	if status != Accepting {
		return deny("reviews are written on cards in accepting")
	}
	if body == "" && newComments == 0 {
		return deny("write a summary or add a comment")
	}
	return nil
}

// CanResolve checks resolving a review thread.
func CanResolve(actor Actor) error {
	if actor != User {
		return deny("only the user resolves review comments; reply to say what you changed")
	}
	return nil
}

// CanManageSprints checks starting, editing or closing a sprint.
func CanManageSprints(actor Actor) error {
	if actor != User {
		return deny("only the user manages sprints")
	}
	return nil
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
