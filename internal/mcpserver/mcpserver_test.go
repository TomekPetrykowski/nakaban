package mcpserver_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/png"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"nakaban/internal/api"
	"nakaban/internal/events"
	"nakaban/internal/mcpserver"
	"nakaban/internal/service"
	"nakaban/internal/store"
	"nakaban/internal/workflow"
)

// TestAgentWorkflow plays the whole agent ↔ user loop through a real MCP client.
func TestAgentWorkflow(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := service.New(db, events.NewHub(), t.TempDir())
	log := slog.New(slog.DiscardHandler)
	for _, b := range []service.BoardInput{{Name: "nakaban", Slug: "nakaban", Key: "AK"}, {Name: "other", Slug: "other", Key: "OT"}} {
		if _, err := svc.CreateBoard(ctx, workflow.User, b); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := svc.CreateCard(ctx, workflow.User, "other", service.CardInput{Title: "elsewhere", Status: "todo"}); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(
		api.Handler(svc, log, api.Options{MCP: mcpserver.Handler(svc, log, mcpserver.Options{})}),
	)
	defer srv.Close()

	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(
		ctx,
		&mcp.StreamableClientTransport{Endpoint: srv.URL + "/mcp/b/nakaban"},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	if got := session.InitializeResult().Instructions; !strings.Contains(got, "backlog") {
		t.Fatalf("instructions: %q", got)
	}
	tools, err := session.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) < 15 {
		t.Fatalf("tools: %v %d", err, len(tools.Tools))
	}

	// call runs a tool and checks whether it succeeded and what it said.
	call := func(name string, args map[string]any, wantOK bool, contains string) *mcp.CallToolResult {
		t.Helper()
		res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			t.Fatalf("%s: protocol error %v", name, err)
		}
		txt := ""
		for _, c := range res.Content {
			if tc, ok := c.(*mcp.TextContent); ok {
				txt += tc.Text + "\n"
			}
		}
		if res.IsError == wantOK {
			t.Fatalf("%s: isError=%v, want ok=%v: %s", name, res.IsError, wantOK, txt)
		}
		if !strings.Contains(txt, contains) {
			t.Fatalf("%s: %q does not contain %q", name, txt, contains)
		}
		return res
	}
	user := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	call("board_overview", nil, true, "nothing approved")
	call(
		"create_card",
		map[string]any{
			"title":       "Login page",
			"description": "Form with validation",
			"checklist":   []string{"Form", "Validation"},
		},
		true,
		"Created AK-1 in the backlog",
	)

	// Not approved yet: the agent cannot start it, nor move it to todo itself.
	call("start_card", map[string]any{"card": "AK-1"}, false, "")
	call("next_card", nil, true, "Nothing to pick up")
	// Cards of other boards are out of reach.
	call("get_card", map[string]any{"card": "OT-1"}, false, "another board")

	_, err = svc.MoveCard(ctx, workflow.User, "AK-1", "todo", "")
	user(err)
	call("next_card", nil, true, "top approved card")
	call("start_card", map[string]any{"card": "ak-1"}, true, "AK-1 is in progress")
	call("checklist_update", map[string]any{"item": 1, "done": true}, true, "- [x] Form (item 1)")
	call(
		"checklist_add",
		map[string]any{"card": "AK-1", "items": []string{"Tests"}},
		true,
		"Tests (item 3)",
	)

	// Waiting for the user in the CLI; the next action clears it.
	call(
		"request_attention",
		map[string]any{"card": "AK-1", "message": "Which auth provider?"},
		true,
		"waiting for the user",
	)
	if c, _ := svc.GetCard(ctx, "AK-1"); c.Attention == nil {
		t.Fatal("attention not set")
	}

	var img bytes.Buffer
	png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 4, 4)))
	call(
		"attach_image",
		map[string]any{
			"card":        "AK-1",
			"name":        "form.png",
			"data_base64": base64.StdEncoding.EncodeToString(img.Bytes()),
		},
		true,
		"![form.png](/files/1)",
	)
	if c, _ := svc.GetCard(ctx, "AK-1"); c.Attention != nil {
		t.Fatal("attention not cleared by the agent's next action")
	}
	res := call("get_card", map[string]any{"card": "AK-1"}, true, "Form with validation")
	if _, ok := res.Content[len(res.Content)-1].(*mcp.ImageContent); !ok {
		t.Fatal("get_card returned no image")
	}

	call(
		"submit_for_review",
		map[string]any{"card": "AK-1", "summary": ""},
		false,
		"write a summary",
	)
	call(
		"submit_for_review",
		map[string]any{"card": "AK-1", "summary": "Done. ![form.png](/files/1)"},
		true,
		"round 1",
	)

	// Without comments the agent can neither take it back nor finish it.
	call("take_back_for_changes", map[string]any{"card": "AK-1"}, false, "open review comments")

	_, err = svc.SubmitReview(
		ctx,
		workflow.User,
		"AK-1",
		service.ReviewInput{Verdict: "comment", Comments: []string{"Button is misaligned"}},
	)
	user(err)
	call("take_back_for_changes", map[string]any{"card": "AK-1"}, true, "Button is misaligned")
	call(
		"reply_to_thread",
		map[string]any{"thread": 1, "body": "Aligned it to the grid."},
		true,
		"Replied in thread 1",
	)
	call(
		"submit_for_review",
		map[string]any{"card": "AK-1", "summary": "Fixed the button."},
		true,
		"round 2",
	)
	call("get_card", map[string]any{"card": "AK-1"}, true, "Aligned it to the grid.")

	// The user's prerogatives stay with the user.
	_, err = svc.SubmitReview(ctx, workflow.User, "AK-1", service.ReviewInput{Verdict: "accept"})
	if service.KindOf(err) != service.Rule {
		t.Fatalf("accepted with an open thread: %v", err)
	}
	user(func() error { _, err := svc.ResolveThread(ctx, workflow.User, 1); return err }())
	_, err = svc.SubmitReview(ctx, workflow.User, "AK-1", service.ReviewInput{Verdict: "accept"})
	user(err)
	call("list_cards", map[string]any{"status": "finished"}, true, "AK-1 [finished] Login page")
	call("list_cards", map[string]any{"status": "done"}, false, "unknown status")

	// Comments work on any card that is not finished.
	call("create_card", map[string]any{"title": "Comment card"}, true, "AK-2")
	call(
		"add_comment",
		map[string]any{"card": "AK-2", "comment": "Which bucket?"},
		true,
		"as thread",
	)
	call("get_card", map[string]any{"card": "AK-2"}, true, "(OPEN, added by you)")
	call("list_cards", map[string]any{"status": "backlog"}, true, "1 open comment")
	call("add_comment", map[string]any{"card": "AK-1", "comment": "Late?"}, false, "finished")

	// The export links images to the server the agent reached.
	call("export_board", nil, true, "=== .nakaban/nakaban/finished/AK-1-login-page.md")
	call("export_board", map[string]any{"include_finished": false}, true, "Write these 2 files")
	call("export_board", nil, true, "]("+srv.URL+"/files/1)")

	// Events carry the agent as the actor, so the UI notifies the user.
	evs, err := svc.EventsAfter(ctx, 0, nil, 100)
	user(err)
	agentEvents := 0
	for _, e := range evs {
		if e.Actor == "agent" {
			agentEvents++
		}
	}
	if agentEvents < 8 {
		t.Fatalf("only %d agent events", agentEvents)
	}
}

func TestUnknownBoard(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := service.New(db, events.NewHub(), t.TempDir())
	log := slog.New(slog.DiscardHandler)
	srv := httptest.NewServer(
		api.Handler(svc, log, api.Options{MCP: mcpserver.Handler(svc, log, mcpserver.Options{})}),
	)
	defer srv.Close()

	res, err := http.Post(srv.URL+"/mcp/b/nope", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 404 || res.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("unknown board: %d %s", res.StatusCode, res.Header.Get("Content-Type"))
	}
}
