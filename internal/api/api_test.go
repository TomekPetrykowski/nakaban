package api

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"nakaban/internal/events"
	"nakaban/internal/service"
	"nakaban/internal/store"
)

func TestAPI(t *testing.T) {
	db, err := store.Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := service.New(db, events.NewHub(), t.TempDir())
	ui := fstest.MapFS{"index.html": {Data: []byte("<!doctype html>app")}}
	srv := httptest.NewServer(Handler(svc, slog.New(slog.DiscardHandler), Options{Frontend: ui}))
	defer srv.Close()

	call := func(method, path, body string) (int, string) {
		t.Helper()
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}

	tests := []struct {
		method, path, body string
		status             int
		contains           string
	}{
		{
			"POST",
			"/api/boards",
			`{"name":"nakaban","slug":"nakaban","key":"AK"}`,
			201,
			`"key":"AK"`,
		},
		{"POST", "/api/boards", `{"name":"x","slug":"nakaban","key":"XX"}`, 409, "already exists"},
		{"POST", "/api/boards", `{"bogus":1}`, 400, "unknown field"},
		{
			"POST",
			"/api/boards/nakaban/cards",
			`{"title":"First","status":"todo"}`,
			201,
			`"id":"AK-1"`,
		},
		{"POST", "/api/cards/AK-1/move", `{"status":"in-progress"}`, 200, `"status":"in-progress"`},
		{"POST", "/api/cards/AK-1/move", `{"status":"accepting"}`, 200, `"reviewRound":1`},
		{"POST", "/api/cards/AK-1/move", `{"status":"finished"}`, 422, "review"},
		{"POST", "/api/cards/AK-1/reviews", `{"verdict":"accept"}`, 201, `"status":"finished"`},
		{"POST", "/api/cards/AK-1/reviews", `{"verdict":"accept"}`, 422, "accepting"},
		{"POST", "/api/threads/99/resolve", ``, 404, "thread not found"},
		{"POST", "/api/cards/AK-1/comments", `{"body":"Too late?"}`, 422, "finished"},
		{"POST", "/api/boards/nakaban/cards", `{"title":"Second"}`, 201, `"id":"AK-2"`},
		{"POST", "/api/cards/AK-2/comments", `{"body":"Scope?"}`, 201, `"openComments":1`},
		{"POST", "/api/threads/1/replies", `{"body":"Narrow."}`, 201, `"replies":[{`},
		{"POST", "/api/threads/1/resolve", ``, 200, `"openComments":0`},
		{"POST", "/api/cards/AK-1/checklist", `{"items":["a","b"]}`, 201, `"text":"b"`},
		{"GET", "/api/boards/nakaban", ``, 200, `"cards":[{`},
		{"GET", "/api/cards/AK-9", ``, 404, "not found"},
		{"GET", "/api/nothing", ``, 404, "no such endpoint"},
		{
			"POST",
			"/api/boards/nakaban/attention",
			`{"session_id":"x","hook_event_name":"Notification","message":"Claude needs your permission to use Bash"}`,
			200,
			`"card":null`,
		},
		{"POST", "/api/boards/nakaban/attention", `not json`, 200, `"card":null`},
		{"DELETE", "/api/boards/nakaban/attention", ``, 200, `"cleared":0`},
		{"POST", "/api/boards/nope/attention", ``, 404, "board not found"},
		{"GET", "/api/notifications?unread=1", ``, 200, `[]`},
		{"POST", "/api/notifications/read-all", ``, 204, ``},
		{"GET", "/healthz", ``, 200, "ok"},
		{"GET", "/", ``, 200, "app"},
		{"GET", "/b/nakaban", ``, 200, "app"},
	}
	for _, tt := range tests {
		status, body := call(tt.method, tt.path, tt.body)
		if status != tt.status || !strings.Contains(body, tt.contains) {
			t.Errorf(
				"%s %s: got %d %s, want %d containing %q",
				tt.method,
				tt.path,
				status,
				body,
				tt.status,
				tt.contains,
			)
		}
	}
}
