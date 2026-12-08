package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"nabakan/internal/store"
)

const (
	keepAlive   = 25 * time.Second
	replayLimit = 500
)

// events streams change events as Server-Sent Events. ?board=<slug> limits them to one board.
// A reconnecting client sends Last-Event-ID and gets what it missed; if it missed more than
// replayLimit events it receives a "resync" event and should refetch.
func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var boardID *int64
	if slug := r.URL.Query().Get("board"); slug != "" {
		v, err := s.svc.GetBoard(ctx, slug, nil)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		boardID = &v.Board.ID
	}

	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no")
	rc := http.NewResponseController(w)

	// Subscribe before replaying so nothing falls between the two.
	sub := s.svc.Hub().Subscribe(boardID)
	defer sub.Close()

	var last int64
	if v := r.Header.Get("Last-Event-ID"); v != "" {
		last, _ = strconv.ParseInt(v, 10, 64)
	}
	fmt.Fprint(w, "retry: 3000\n\n")
	if last > 0 {
		missed, err := s.svc.EventsAfter(ctx, last, boardID, replayLimit+1)
		if err != nil {
			s.log.Error("sse replay", "err", err)
			return
		}
		if len(missed) > replayLimit {
			fmt.Fprint(w, "event: resync\ndata: {}\n\n")
			missed = nil
		}
		for _, e := range missed {
			writeEvent(w, e)
			last = e.ID
		}
	}
	rc.Flush()

	tick := time.NewTicker(keepAlive)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			fmt.Fprint(w, ": keep-alive\n\n")
		case e := <-sub.C:
			if e.ID <= last {
				continue // already sent during replay
			}
			writeEvent(w, e)
			last = e.ID
		}
		if err := rc.Flush(); err != nil {
			return
		}
	}
}

func writeEvent(w http.ResponseWriter, e *store.Event) {
	board := e.Board
	data, _ := json.Marshal(struct {
		Type    string          `json:"type"`
		Actor   string          `json:"actor"`
		Board   string          `json:"board,omitempty"`
		At      string          `json:"at"`
		Payload json.RawMessage `json:"payload"`
	}{e.Type, e.Actor, board, e.CreatedAt, json.RawMessage(e.Payload)})
	fmt.Fprintf(w, "id: %d\nevent: change\ndata: %s\n\n", e.ID, data)
}
