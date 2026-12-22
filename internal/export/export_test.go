package export

import (
	"archive/zip"
	"bytes"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nakaban/internal/service"
	"nakaban/internal/store"
)

var update = flag.Bool("update", false, "rewrite the golden files")

func ptr[T any](v T) *T { return &v }

// snapshot is a fixed board, so the output is byte-for-byte stable.
func snapshot() *service.Snapshot {
	sp := &store.Sprint{
		ID:       2,
		Name:     "Sprint 2",
		Goal:     "Wire the UI to the backend",
		StartsOn: ptr("2026-12-01"),
		EndsOn:   ptr("2026-12-14"),
		Status:   "active",
	}
	img := store.Attachment{ID: 7, Name: "form.png", Mime: "image/png", Width: 4, Height: 4}
	return &service.Snapshot{
		Board: &store.Board{
			Slug:        "nakaban",
			Name:        "nakaban",
			Key:         "AK",
			Description: "Kanban for agents | humans",
		},
		Sprints: []*store.Sprint{{ID: 1, Name: "Sprint 1", Status: "closed"}, sp},
		Cards: []*store.Card{
			{
				Ref: "AK-1", Title: "Idea: dark mode", Status: "backlog", CreatedBy: "agent", CreatedAt: "2026-12-01T10:00:00Z",
				Comments: []*store.Thread{
					{
						Author:  "agent",
						Body:    "Follow the system theme?",
						Replies: []*store.Reply{{Author: "user", Body: "Yes, with a toggle."}},
					},
				},
			},
			{
				Ref: "AK-2", Title: `Login page "v2"`, Status: "in-progress", SprintID: ptr(int64(2)), CreatedBy: "user",
				Description: "Build the form.\n\n![form.png](/files/7)", ReviewState: "changes_requested", ReviewRound: 1,
				CreatedAt: "2026-12-02T10:00:00Z", StartedAt: ptr("2026-12-03T09:00:00Z"),
				Checklist: []store.ChecklistItem{{Text: "Form", Done: true}, {Text: "Validation"}},
				Files:     []store.Attachment{img},
				Timeline: []*store.TimelineEntry{
					{
						Type:   "submission",
						Author: "agent",
						Round:  1,
						At:     "2026-12-04T10:00:00Z",
						Body:   "Form done.",
					},
					{
						Type:    "review",
						Author:  "user",
						Verdict: "comment",
						Round:   1,
						At:      "2026-12-04T12:00:00Z",
						Threads: []*store.Thread{
							{
								Body:    "Button is\nmisaligned",
								Replies: []*store.Reply{{Author: "agent", Body: "Fixed."}},
							},
							{Body: "Typo", ResolvedAt: ptr("2026-12-05T08:00:00Z")},
						},
					},
					{Type: "taken-back", Author: "agent", Round: 1, At: "2026-12-04T13:00:00Z"},
				},
			},
			{
				Ref:        "AK-3",
				Title:      "SQLite store",
				Status:     "finished",
				SprintID:   ptr(int64(1)),
				CreatedBy:  "user",
				CreatedAt:  "2026-11-20T10:00:00Z",
				FinishedAt: ptr("2026-11-25T10:00:00Z"),
			},
		},
	}
}

func TestGolden(t *testing.T) {
	files := Build(snapshot(), Options{IncludeFinished: true, BaseURL: "https://kanban.lan"})
	var got strings.Builder
	for _, f := range files {
		got.WriteString("=== " + f.Path + "\n" + f.Content + "\n")
	}
	golden := filepath.Join("testdata", "board.golden")
	if *update {
		os.WriteFile(golden, []byte(got.String()), 0o644)
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err, "(run go test ./internal/export -update)")
	}
	if got.String() != string(want) {
		t.Errorf(
			"export differs from %s; run with -update if the change is intended\n%s",
			golden,
			got.String(),
		)
	}
}

func TestOptions(t *testing.T) {
	paths := func(files []File) string {
		var p []string
		for _, f := range files {
			p = append(p, f.Path)
		}
		return strings.Join(p, " ")
	}
	files := Build(snapshot(), Options{})
	if strings.Contains(paths(files), "finished/") {
		t.Fatalf("finished card exported: %s", paths(files))
	}

	files = Build(snapshot(), Options{IncludeFinished: true, Assets: true})
	if !strings.Contains(paths(files), ".nakaban/nakaban/assets/7.png") {
		t.Fatalf("asset missing: %s", paths(files))
	}
	for _, f := range files {
		if strings.HasSuffix(f.Path, "AK-2-login-page-v2.md") &&
			!strings.Contains(f.Content, "![form.png](../assets/7.png)") {
			t.Fatalf("image not linked to the asset:\n%s", f.Content)
		}
	}

	var buf bytes.Buffer
	err := WriteZip(&buf, files, func(id int64) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader("PNG")), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil || len(zr.File) != len(files) {
		t.Fatalf("zip: %v, %d entries", err, len(zr.File))
	}

	// Writing into a directory replaces the board's old folder.
	dir := t.TempDir()
	stale := filepath.Join(dir, ".nakaban", "nakaban", "todo", "AK-9-gone.md")
	os.MkdirAll(filepath.Dir(stale), 0o755)
	os.WriteFile(stale, []byte("old"), 0o644)
	if err := WriteDir(dir, files, func(int64) (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("PNG")), nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatal("stale card file survived")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, ".nakaban", "nakaban", "assets", "7.png")); string(
		b,
	) != "PNG" {
		t.Fatal("asset not written")
	}
}
