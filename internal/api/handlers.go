package api

import (
	"net/http"
	"strconv"

	"nabakan/internal/service"
)

// ---------- boards ----------

func (s *Server) listBoards(w http.ResponseWriter, r *http.Request) {
	boards, err := s.svc.ListBoards(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, boards)
}

func (s *Server) createBoard(w http.ResponseWriter, r *http.Request) {
	var in service.BoardInput
	if !decode(w, r, &in) {
		return
	}
	b, err := s.svc.CreateBoard(r.Context(), actor, in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

func (s *Server) getBoard(w http.ResponseWriter, r *http.Request) {
	var sprint *int64
	if v := r.URL.Query().Get("sprint"); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid sprint id")
			return
		}
		sprint = &id
	}
	v, err := s.svc.GetBoard(r.Context(), r.PathValue("slug"), sprint)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) updateBoard(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
	}
	if !decode(w, r, &in) {
		return
	}
	b, err := s.svc.UpdateBoard(r.Context(), actor, r.PathValue("slug"), in.Name, in.Description)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) archiveBoard(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.ArchiveBoard(r.Context(), actor, r.PathValue("slug")); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------- sprints ----------

func (s *Server) startSprint(w http.ResponseWriter, r *http.Request) {
	var in service.SprintInput
	if !decode(w, r, &in) {
		return
	}
	sp, err := s.svc.StartSprint(r.Context(), actor, r.PathValue("slug"), in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, sp)
}

func (s *Server) updateSprint(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in service.SprintInput
	if !decode(w, r, &in) {
		return
	}
	sp, err := s.svc.UpdateSprint(r.Context(), actor, id, in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, sp)
}

func (s *Server) closeSprint(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in service.CloseInput
	if !decode(w, r, &in) {
		return
	}
	next, err := s.svc.CloseSprint(r.Context(), actor, id, in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"next": next})
}

// ---------- cards ----------

func (s *Server) createCard(w http.ResponseWriter, r *http.Request) {
	var in service.CardInput
	if !decode(w, r, &in) {
		return
	}
	c, err := s.svc.CreateCard(r.Context(), actor, r.PathValue("slug"), in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (s *Server) getCard(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.GetCard(r.Context(), r.PathValue("ref"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (s *Server) updateCard(w http.ResponseWriter, r *http.Request) {
	var in service.CardPatch
	if !decode(w, r, &in) {
		return
	}
	c, err := s.svc.UpdateCard(r.Context(), actor, r.PathValue("ref"), in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (s *Server) deleteCard(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteCard(r.Context(), actor, r.PathValue("ref")); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) moveCard(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Status string `json:"status"`
		Before string `json:"before"`
	}
	if !decode(w, r, &in) {
		return
	}
	c, err := s.svc.MoveCard(r.Context(), actor, r.PathValue("ref"), in.Status, in.Before)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (s *Server) dismissAttention(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.ClearAttention(r.Context(), actor, r.PathValue("ref"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// ---------- checklist ----------

func (s *Server) addChecklist(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Items []string `json:"items"`
	}
	if !decode(w, r, &in) {
		return
	}
	c, err := s.svc.AddChecklistItems(r.Context(), actor, r.PathValue("ref"), in.Items)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (s *Server) updateChecklist(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in service.ChecklistPatch
	if !decode(w, r, &in) {
		return
	}
	c, err := s.svc.UpdateChecklistItem(r.Context(), actor, id, in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (s *Server) deleteChecklist(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	c, err := s.svc.DeleteChecklistItem(r.Context(), actor, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// ---------- reviews ----------

func (s *Server) submitReview(w http.ResponseWriter, r *http.Request) {
	var in service.ReviewInput
	if !decode(w, r, &in) {
		return
	}
	c, err := s.svc.SubmitReview(r.Context(), actor, r.PathValue("ref"), in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

// askQuestion starts a thread outside the review, on a card in any state but finished.
func (s *Server) askQuestion(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Body string `json:"body"`
	}
	if !decode(w, r, &in) {
		return
	}
	c, _, err := s.svc.AskQuestion(r.Context(), actor, r.PathValue("ref"), in.Body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (s *Server) replyToThread(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Body string `json:"body"`
	}
	if !decode(w, r, &in) {
		return
	}
	c, err := s.svc.ReplyToThread(r.Context(), actor, id, in.Body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (s *Server) resolveThread(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	c, err := s.svc.ResolveThread(r.Context(), actor, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}
