// Package mcpserver exposes a board to an AI agent over MCP (Streamable HTTP) at
// /mcp/b/{slug}. Every tool acts as the agent; the workflow rules in internal/workflow decide
// what it may do, and refusals come back as tool errors that say what to do instead.
package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"nakaban/internal/service"
	"nakaban/internal/workflow"
)

const agent = workflow.Agent

// Options configures the MCP handler.
type Options struct {
	// MaxUpload limits one image sent with attach_image, in bytes.
	MaxUpload int64
	// Version is reported to clients.
	Version string
	// PublicURL is the server address used in exported image links. Empty: derived from
	// each request.
	PublicURL string
}

// baseHeader carries the server's address to the tools; the handler always overwrites it.
const baseHeader = "X-Nakaban-Base-Url"

// BaseURL is how the client reached this server, e.g. http://kanban.lan:8080.
func BaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

// Handler serves MCP for every board under /mcp/b/{slug}. Each board gets its own server,
// whose tools only see that board.
func Handler(svc *service.Service, log *slog.Logger, opt Options) http.Handler {
	if opt.MaxUpload <= 0 {
		opt.MaxUpload = 10 << 20
	}
	var mu sync.Mutex
	servers := map[string]*mcp.Server{}
	serverFor := func(slug string) *mcp.Server {
		mu.Lock()
		defer mu.Unlock()
		if s, ok := servers[slug]; ok {
			return s
		}
		s := newServer(&board{svc: svc, log: log, slug: slug, opt: opt})
		servers[slug] = s
		return s
	}

	// Stateless: no session to lose when the server restarts, and nothing here needs one.
	stream := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		return serverFor(r.PathValue("slug"))
	}, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, Logger: log})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")
		if _, err := svc.GetBoard(r.Context(), slug, nil); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{
				"error": fmt.Sprintf(
					"there is no board %q on this nakaban server, or it is archived; check the URL in .mcp.json",
					slug,
				),
			})
			return
		}
		base := opt.PublicURL
		if base == "" {
			base = BaseURL(r)
		}
		r.Header.Set(baseHeader, strings.TrimRight(base, "/"))
		stream.ServeHTTP(w, r)
	})
}

// board is the agent's view of one board.
type board struct {
	svc  *service.Service
	log  *slog.Logger
	slug string
	opt  Options
}

func newServer(b *board) *mcp.Server {
	s := mcp.NewServer(
		&mcp.Implementation{
			Name:    "nakaban",
			Title:   "nakaban board " + b.slug,
			Version: b.opt.Version,
		},
		&mcp.ServerOptions{Instructions: instructions(b.slug)},
	)
	b.register(s)
	return s
}

func instructions(slug string) string {
	return `nakaban is the shared kanban board for this repository (board "` + slug + `"). The user watches it in the browser and reviews your work there. Use it to plan and report your work.

Columns: backlog → todo → in-progress → accepting → finished.
- Propose new work with create_card; it lands in the backlog. Only the user moves a card to todo, which means "approved, you may take it".
- Take work only from todo: next_card suggests what to do, start_card moves it to in-progress. Keep its checklist up to date as you go.
- When done, submit_for_review with a summary of what changed and how to check it. Attach screenshots with attach_image when they help.
- Only the user accepts a card (accepting → finished) and only the user resolves review comments.
- When the user asks you to address review comments, call take_back_for_changes (allowed only while comments are open), fix things, answer each thread with reply_to_thread, then submit_for_review again.
- Comments that can wait for the user (scope, choices on a card you proposed, anything unclear in the backlog) go on the card with add_comment. The user answers in that thread on the board; get_card shows the answers. Comments the user added appear there too: answer them with reply_to_thread. Only the user resolves comments, and an open comment blocks Accept.
- Before you ask the user something in the terminal and wait for the answer, call request_attention on the card so the board shows you are waiting. Your next action on the card clears it.
- When the user wants the board saved in the repository, call export_board and write the files it returns.
- Tool errors explain the rule that blocked you and what to do instead. Do not try to work around them.

Start with board_overview.`
}

// handler wraps a tool: logs the call and turns errors into tool errors the agent can read.
func handler[In any](
	b *board,
	name string,
	fn func(ctx context.Context, in In) (*mcp.CallToolResult, error),
) mcp.ToolHandlerFor[In, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		res, err := fn(ctx, in)
		if err != nil {
			if service.KindOf(err) == 0 {
				b.log.Error("mcp tool failed", "board", b.slug, "tool", name, "err", err)
				err = fmt.Errorf(
					"the nakaban server failed to do this (%v); try again, and tell the user if it keeps failing",
					err,
				)
			} else {
				b.log.Info("mcp tool refused", "board", b.slug, "tool", name, "reason", err)
			}
			return nil, nil, err
		}
		b.log.Info("mcp tool", "board", b.slug, "tool", name)
		return res, nil, nil
	}
}

func text(format string, args ...any) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf(format, args...)}},
	}
}

func refusal(format string, args ...any) error {
	return &service.Error{Kind: service.Rule, Message: fmt.Sprintf(format, args...)}
}
