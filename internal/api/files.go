package api

import (
	"errors"
	"net/http"
	"os"
	"strconv"
)

// upload takes one image as the multipart field "file" and attaches it to the card.
func (s *Server) upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, s.maxUpload+1<<20)
	file, header, err := r.FormFile("file")
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeError(w, http.StatusRequestEntityTooLarge, "the image is too large")
			return
		}
		writeError(w, http.StatusBadRequest, "send the image as the multipart field \"file\"")
		return
	}
	defer file.Close()
	att, err := s.svc.AddImage(r.Context(), actor, r.PathValue("ref"), header.Filename, file, s.maxUpload)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, att)
}

// serveFile sends an uploaded image. Files never change, so browsers may cache them forever.
func (s *Server) serveFile(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	f, err := s.svc.OpenFile(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	fh, err := os.Open(f.Path)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	defer fh.Close()
	st, err := fh.Stat()
	if err != nil {
		s.fail(w, r, err)
		return
	}
	h := w.Header()
	h.Set("Content-Type", f.Mime)
	h.Set("Cache-Control", "public, max-age=31536000, immutable")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'")
	http.ServeContent(w, r, "", st.ModTime(), fh)
}
