// Package api is the HTTP layer for the browser UI: JSON REST endpoints, the SSE stream and
// the embedded frontend. Every request acts as the user.
package api

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"

	"nabakan/internal/service"
	"nabakan/internal/workflow"
)

const actor = workflow.User

// Server holds the HTTP handlers.
type Server struct {
	svc       *service.Service
	log       *slog.Logger
	maxUpload int64
}

// Options configures the handler.
type Options struct {
	// Frontend is the built SPA (web/dist). Ignored when DevProxy is set.
	Frontend fs.FS
	// DevProxy is the Vite dev server URL; non-API requests go there.
	DevProxy string
	// MaxUpload limits one image upload, in bytes (default 10 MB).
	MaxUpload int64
	// MCP serves the agents' endpoint at /mcp/b/{slug}.
	MCP http.Handler
}

// Handler builds the HTTP handler.
func Handler(svc *service.Service, log *slog.Logger, opt Options) http.Handler {
	s := &Server{svc: svc, log: log, maxUpload: opt.MaxUpload}
	if s.maxUpload <= 0 {
		s.maxUpload = 10 << 20
	}
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET /healthz",
		func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok\n")) },
	)

	mux.HandleFunc("GET /api/boards", s.listBoards)
	mux.HandleFunc("POST /api/boards", s.createBoard)
	mux.HandleFunc("GET /api/boards/{slug}", s.getBoard)
	mux.HandleFunc("PATCH /api/boards/{slug}", s.updateBoard)
	mux.HandleFunc("DELETE /api/boards/{slug}", s.archiveBoard)
	mux.HandleFunc("POST /api/boards/{slug}/cards", s.createCard)
	mux.HandleFunc("POST /api/boards/{slug}/sprints", s.startSprint)
	mux.HandleFunc("GET /api/boards/{slug}/export.zip", s.exportZip)

	mux.HandleFunc("PATCH /api/sprints/{id}", s.updateSprint)
	mux.HandleFunc("POST /api/sprints/{id}/close", s.closeSprint)

	mux.HandleFunc("GET /api/cards/{ref}", s.getCard)
	mux.HandleFunc("PATCH /api/cards/{ref}", s.updateCard)
	mux.HandleFunc("DELETE /api/cards/{ref}", s.deleteCard)
	mux.HandleFunc("POST /api/cards/{ref}/move", s.moveCard)
	mux.HandleFunc("DELETE /api/cards/{ref}/attention", s.dismissAttention)
	mux.HandleFunc("POST /api/cards/{ref}/checklist", s.addChecklist)
	mux.HandleFunc("POST /api/cards/{ref}/attachments", s.upload)
	mux.HandleFunc("GET /files/{id}", s.serveFile)
	mux.HandleFunc("POST /api/cards/{ref}/reviews", s.submitReview)
	mux.HandleFunc("POST /api/cards/{ref}/questions", s.askQuestion)
	mux.HandleFunc("POST /api/threads/{id}/replies", s.replyToThread)
	mux.HandleFunc("POST /api/threads/{id}/resolve", s.resolveThread)
	mux.HandleFunc("PATCH /api/checklist/{id}", s.updateChecklist)
	mux.HandleFunc("DELETE /api/checklist/{id}", s.deleteChecklist)

	mux.HandleFunc("GET /api/notifications", s.listNotifications)
	mux.HandleFunc("POST /api/notifications/read-all", s.readAllNotifications)
	mux.HandleFunc("POST /api/notifications/{id}/read", s.readNotification)

	// Claude Code hooks (see the board settings for the snippet).
	mux.HandleFunc("POST /api/boards/{slug}/attention", s.hookAttention)
	mux.HandleFunc("DELETE /api/boards/{slug}/attention", s.hookClear)

	mux.HandleFunc("GET /api/events", s.events)

	if opt.MCP != nil {
		mux.Handle("/mcp/b/{slug}", opt.MCP)
	}
	// No auth: OAuth discovery by MCP clients must get a plain 404, not the SPA.
	mux.HandleFunc("/.well-known/", http.NotFound)
	mux.HandleFunc("/mcp/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "the MCP address is /mcp/b/<board-slug>")
	})

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "no such endpoint")
	})

	if opt.DevProxy != "" {
		target, err := url.Parse(opt.DevProxy)
		if err == nil {
			mux.Handle("/", httputil.NewSingleHostReverseProxy(target))
		}
	} else if opt.Frontend != nil {
		mux.Handle("/", frontend(opt.Frontend))
	}
	return s.logRequests(mux)
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: 200}
		next.ServeHTTP(rec, r)
		if strings.HasPrefix(r.URL.Path, "/api/") && r.URL.Path != "/api/events" {
			s.log.Debug("request", "method", r.Method, "path", r.URL.Path, "status", rec.status)
		}
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// Flush lets SSE work through the recorder.
func (r *statusRecorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap exposes the underlying writer to http.ResponseController.
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// ---------- helpers ----------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// fail maps service errors to HTTP statuses.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	var se *service.Error
	if errors.As(err, &se) {
		status := map[service.Kind]int{
			service.Invalid:  http.StatusBadRequest,
			service.NotFound: http.StatusNotFound,
			service.Conflict: http.StatusConflict,
			service.Rule:     http.StatusUnprocessableEntity,
		}[se.Kind]
		writeError(w, status, se.Message)
		return
	}
	s.log.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	writeError(
		w,
		http.StatusInternalServerError,
		"something went wrong on the server; check its log",
	)
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	body := http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return false
	}
	return true
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return id, true
}
