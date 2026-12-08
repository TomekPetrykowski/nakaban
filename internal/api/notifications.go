package api

import (
	"encoding/json"
	"io"
	"net/http"
)

func (s *Server) listNotifications(w http.ResponseWriter, r *http.Request) {
	list, err := s.svc.ListNotifications(r.Context(), r.URL.Query().Get("unread") == "1")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) readNotification(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.svc.MarkNotificationRead(r.Context(), id); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) readAllNotifications(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.MarkAllNotificationsRead(r.Context()); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// hookAttention is called by Claude Code's Notification hook, which pipes its event JSON
// ({"message": "...", "session_id": ..., ...}) to curl. Only "message" is used; anything
// else, or no body at all, is fine.
func (s *Server) hookAttention(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Message string `json:"message"`
	}
	body, _ := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	_ = json.Unmarshal(body, &in) // lenient on purpose: hooks must never fail loudly
	c, err := s.svc.HookAttention(r.Context(), r.PathValue("slug"), in.Message)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var ref *string
	if c != nil {
		ref = &c.Ref
	}
	writeJSON(w, http.StatusOK, map[string]any{"card": ref})
}

// hookClear is called by Claude Code's UserPromptSubmit hook: the user answered.
func (s *Server) hookClear(w http.ResponseWriter, r *http.Request) {
	n, err := s.svc.HookClear(r.Context(), r.PathValue("slug"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"cleared": n})
}
