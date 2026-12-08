package api

import (
	"io"
	"net/http"
	"os"

	"nabakan/internal/export"
)

// exportZip sends the board as a zip of markdown files plus images, ready to unpack in the
// repository root. ?finished=0 leaves finished cards out.
func (s *Server) exportZip(w http.ResponseWriter, r *http.Request) {
	snap, err := s.svc.Snapshot(r.Context(), r.PathValue("slug"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	files := export.Build(snap, export.Options{IncludeFinished: r.URL.Query().Get("finished") != "0", Assets: true})
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="nabakan-`+snap.Board.Slug+`.zip"`)
	err = export.WriteZip(w, files, func(id int64) (io.ReadCloser, error) {
		f, err := s.svc.OpenFile(r.Context(), id)
		if err != nil {
			return nil, err
		}
		return os.Open(f.Path)
	})
	if err != nil {
		// Headers are gone already; the client gets a truncated zip.
		s.log.Error("export zip", "board", snap.Board.Slug, "err", err)
	}
}
