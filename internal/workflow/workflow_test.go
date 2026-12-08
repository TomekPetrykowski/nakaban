package workflow

import "testing"

// The full actor × from × to table for plain moves. Keep in sync with AGENTS.md.
func TestCanMove(t *testing.T) {
	type key struct {
		from, to Status
	}
	// Moves the agent may make; with open review threads where noted.
	agentAllowed := map[key]bool{
		{Todo, InProgress}:      true,
		{InProgress, Todo}:      true,
		{InProgress, Accepting}: true,
	}
	// Plain moves the user may not make (they go through a review instead).
	userDenied := map[key]bool{
		{Accepting, Finished}:   true,
		{Accepting, InProgress}: true,
	}

	for _, from := range Statuses {
		for _, to := range Statuses {
			k := key{from, to}
			same := from == to

			t.Run("agent "+string(from)+"→"+string(to), func(t *testing.T) {
				err := CanMove(Agent, from, to, Facts{})
				want := same || agentAllowed[k]
				if (err == nil) != want {
					t.Fatalf("got err=%v, want allowed=%v", err, want)
				}
			})

			t.Run("user "+string(from)+"→"+string(to), func(t *testing.T) {
				err := CanMove(User, from, to, Facts{})
				want := same || !userDenied[k]
				if (err == nil) != want {
					t.Fatalf("got err=%v, want allowed=%v", err, want)
				}
			})
		}
	}
}

func TestAgentTakeBack(t *testing.T) {
	if err := CanMove(Agent, Accepting, InProgress, Facts{OpenThreads: 0}); err == nil {
		t.Fatal("agent took back a card without open comments")
	}
	if err := CanMove(Agent, Accepting, InProgress, Facts{OpenThreads: 2}); err != nil {
		t.Fatalf("agent could not take back a card with open comments: %v", err)
	}
	// Open comments never let the agent finish a card.
	if err := CanMove(Agent, Accepting, Finished, Facts{OpenThreads: 2}); err == nil {
		t.Fatal("agent finished a card")
	}
}

func TestCanCreate(t *testing.T) {
	for _, s := range Statuses {
		if err := CanCreate(User, s); err != nil {
			t.Errorf("user create in %s: %v", s, err)
		}
		err := CanCreate(Agent, s)
		if (err == nil) != (s == Backlog) {
			t.Errorf("agent create in %s: err=%v", s, err)
		}
	}
	if err := CanCreate(User, "done"); err == nil {
		t.Error("unknown status accepted")
	}
}

func TestReviews(t *testing.T) {
	tests := []struct {
		name string
		err  error
		ok   bool
	}{
		{"accept", CanAccept(User, Accepting, Facts{}), true},
		{"accept with open threads", CanAccept(User, Accepting, Facts{OpenThreads: 1}), false},
		{"accept outside accepting", CanAccept(User, InProgress, Facts{}), false},
		{"agent accepts", CanAccept(Agent, Accepting, Facts{}), false},
		{"request changes", CanRequestChanges(User, Accepting, 1), true},
		{"request changes without comments", CanRequestChanges(User, Accepting, 0), false},
		{"request changes outside accepting", CanRequestChanges(User, Todo, 1), false},
		{"agent requests changes", CanRequestChanges(Agent, Accepting, 1), false},
		{"comment with body", CanComment(User, Accepting, "looks good", 0), true},
		{"comment with thread", CanComment(User, Accepting, "", 1), true},
		{"empty comment", CanComment(User, Accepting, "", 0), false},
		{"agent reviews", CanComment(Agent, Accepting, "x", 0), false},
		{"accept with open questions", CanAccept(User, Accepting, Facts{OpenQuestions: 1}), false},
		{"agent asks in backlog", CanAsk(Agent, Backlog), true},
		{"agent asks in progress", CanAsk(Agent, InProgress), true},
		{"user asks in todo", CanAsk(User, Todo), true},
		{"ask on a finished card", CanAsk(Agent, Finished), false},
		{"user resolves", CanResolve(User), true},
		{"agent resolves", CanResolve(Agent), false},
		{"user manages sprints", CanManageSprints(User), true},
		{"agent manages sprints", CanManageSprints(Agent), false},
	}
	for _, tt := range tests {
		if (tt.err == nil) != tt.ok {
			t.Errorf("%s: err=%v, want ok=%v", tt.name, tt.err, tt.ok)
		}
	}
}
