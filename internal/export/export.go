// Package export turns a board into a tree of markdown files for the repository:
//
//	.nakaban/<slug>/README.md                   overview: sprint, cards per column
//	.nakaban/<slug>/<status>/<REF>-<title>.md   one file per card, YAML front matter
//	.nakaban/<slug>/assets/<id>.<ext>           images (zip and CLI exports only)
//
// The output depends only on the board's data, never on the time of the export, so an
// unchanged board produces an unchanged tree and commits stay quiet.
package export

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"nakaban/internal/service"
	"nakaban/internal/store"
)

// Root is the directory that holds exported boards, relative to the repository root.
const Root = ".nakaban"

var statuses = []struct{ id, label string }{
	{"backlog", "Backlog"},
	{"todo", "Todo"},
	{"in-progress", "In progress"},
	{"accepting", "Accepting"},
	{"finished", "Finished"},
}

// Options shape an export.
type Options struct {
	// IncludeFinished exports finished cards too (from every sprint).
	IncludeFinished bool
	// Assets links images to files under assets/ that the caller writes (see Asset);
	// otherwise images link to BaseURL/files/<id>.
	Assets bool
	// BaseURL is the server address for image links, e.g. https://kanban.lan. Empty keeps
	// the links relative to the server (/files/<id>).
	BaseURL string
}

// File is one exported file. Asset is set for images: the attachment to copy into Path.
type File struct {
	Path    string
	Content string
	Asset   *store.Attachment
}

// Build lays out the board as files.
func Build(snap *service.Snapshot, opt Options) []File {
	dir := path.Join(Root, snap.Board.Slug)
	sprints := map[int64]*store.Sprint{}
	var active *store.Sprint
	for _, s := range snap.Sprints {
		sprints[s.ID] = s
		if s.Status == "active" {
			active = s
		}
	}

	var cards []*store.Card
	for _, c := range snap.Cards {
		if c.Status != "finished" || opt.IncludeFinished {
			cards = append(cards, c)
		}
	}

	// Any image may be linked from any card, so index them all.
	all := map[int64]*store.Attachment{}
	for _, c := range snap.Cards {
		for i := range c.Files {
			all[c.Files[i].ID] = &c.Files[i]
		}
	}

	files := []File{
		{Path: path.Join(dir, "README.md"), Content: readme(snap.Board, active, sprints, cards)},
	}
	used := map[int64]bool{}
	for _, c := range cards {
		for _, f := range c.Files {
			used[f.ID] = true
		}
		body := linkImages(cardFile(c, sprints), opt, all, used)
		files = append(files, File{Path: path.Join(dir, cardPath(c)), Content: body})
	}
	if opt.Assets {
		for _, c := range snap.Cards {
			for i := range c.Files {
				if a := &c.Files[i]; used[a.ID] {
					files = append(
						files,
						File{Path: path.Join(dir, "assets", assetName(a)), Asset: a},
					)
				}
			}
		}
	}
	return files
}

func cardPath(c *store.Card) string {
	return path.Join(c.Status, c.Ref+"-"+slugify(c.Title)+".md")
}

func assetName(a *store.Attachment) string {
	ext := map[string]string{"image/png": ".png", "image/jpeg": ".jpg", "image/gif": ".gif", "image/webp": ".webp"}[a.Mime]
	return fmt.Sprintf("%d%s", a.ID, ext)
}

var fileLink = regexp.MustCompile(`\]\(/files/(\d+)\)`)

// linkImages points /files/<id> links in a card file at the exported assets (and marks them
// used), or at the server when there are no assets or the image is unknown.
func linkImages(
	md string,
	opt Options,
	all map[int64]*store.Attachment,
	used map[int64]bool,
) string {
	return fileLink.ReplaceAllStringFunc(md, func(m string) string {
		id, _ := strconv.ParseInt(fileLink.FindStringSubmatch(m)[1], 10, 64)
		if a := all[id]; opt.Assets && a != nil {
			used[id] = true
			return "](../assets/" + assetName(a) + ")"
		}
		return fmt.Sprintf("](%s/files/%d)", opt.BaseURL, id)
	})
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	s = strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(s), "-"), "-")
	if len(s) > 50 {
		s = strings.TrimRight(s[:50], "-")
	}
	if s == "" {
		s = "card"
	}
	return s
}

// yamlString quotes a value for YAML front matter; JSON strings are valid YAML.
func yamlString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func readme(
	b *store.Board,
	active *store.Sprint,
	sprints map[int64]*store.Sprint,
	cards []*store.Card,
) string {
	var w strings.Builder
	fmt.Fprintf(&w, "# %s\n\n", b.Name)
	if b.Description != "" {
		fmt.Fprintf(&w, "%s\n\n", b.Description)
	}
	fmt.Fprintf(
		&w,
		"Snapshot of the nakaban board `%s`. The board is the source of truth; this folder is regenerated on export.\n\n",
		b.Slug,
	)
	if active != nil {
		fmt.Fprintf(&w, "**Active sprint:** %s", active.Name)
		if active.StartsOn != nil || active.EndsOn != nil {
			fmt.Fprintf(&w, " (%s – %s)", deref(active.StartsOn, "?"), deref(active.EndsOn, "?"))
		}
		w.WriteString("\n\n")
		if active.Goal != "" {
			fmt.Fprintf(&w, "**Goal:** %s\n\n", active.Goal)
		}
	}
	for _, st := range statuses {
		var col []*store.Card
		for _, c := range cards {
			if c.Status == st.id {
				col = append(col, c)
			}
		}
		if len(col) == 0 {
			continue
		}
		fmt.Fprintf(
			&w,
			"## %s (%d)\n\n| Card | Title | Checklist | Sprint |\n|---|---|---|---|\n",
			st.label,
			len(col),
		)
		for _, c := range col {
			sprint := ""
			if c.SprintID != nil && sprints[*c.SprintID] != nil {
				sprint = sprints[*c.SprintID].Name
			}
			fmt.Fprintf(
				&w,
				"| [%s](%s) | %s | %s | %s |\n",
				c.Ref,
				cardPath(c),
				tableCell(c.Title),
				progress(c),
				tableCell(sprint),
			)
		}
		w.WriteString("\n")
	}
	return w.String()
}

func cardFile(c *store.Card, sprints map[int64]*store.Sprint) string {
	var w strings.Builder
	w.WriteString("---\n")
	fmt.Fprintf(&w, "id: %s\ntitle: %s\nstatus: %s\n", c.Ref, yamlString(c.Title), c.Status)
	if c.SprintID != nil && sprints[*c.SprintID] != nil {
		fmt.Fprintf(&w, "sprint: %s\n", yamlString(sprints[*c.SprintID].Name))
	}
	if c.ReviewRound > 0 {
		fmt.Fprintf(&w, "review_state: %s\nreview_round: %d\n", c.ReviewState, c.ReviewRound)
	}
	fmt.Fprintf(&w, "created_by: %s\ncreated_at: %s\n", c.CreatedBy, c.CreatedAt)
	for _, d := range []struct {
		k string
		v *string
	}{{"started_at", c.StartedAt}, {"submitted_at", c.SubmittedAt}, {"finished_at", c.FinishedAt}} {
		if d.v != nil {
			fmt.Fprintf(&w, "%s: %s\n", d.k, *d.v)
		}
	}
	w.WriteString("---\n\n")
	fmt.Fprintf(&w, "# %s %s\n\n", c.Ref, c.Title)
	if strings.TrimSpace(c.Description) != "" {
		w.WriteString(strings.TrimSpace(c.Description) + "\n\n")
	}
	if len(c.Checklist) > 0 {
		w.WriteString("## Checklist\n\n")
		for _, i := range c.Checklist {
			mark := " "
			if i.Done {
				mark = "x"
			}
			fmt.Fprintf(&w, "- [%s] %s\n", mark, i.Text)
		}
		w.WriteString("\n")
	}
	if len(c.Comments) > 0 {
		w.WriteString("## Comments\n\n")
		for _, th := range c.Comments {
			state := "open"
			if th.ResolvedAt != nil {
				state = "resolved"
			}
			fmt.Fprintf(
				&w,
				"- [%s] %s: %s\n",
				state,
				strings.ToLower(map[string]string{"agent": "Agent", "user": "User"}[th.Author]),
				quoteBlock(th.Body),
			)
			for _, r := range th.Replies {
				fmt.Fprintf(
					&w,
					"  - %s: %s\n",
					strings.ToLower(map[string]string{"agent": "Agent", "user": "User"}[r.Author]),
					quoteBlock(r.Body),
				)
			}
		}
		w.WriteString("\n")
	}
	if len(c.Timeline) > 0 {
		w.WriteString("## Review\n")
		for _, e := range c.Timeline {
			who := map[string]string{"agent": "Agent", "user": "User"}[e.Author]
			day := e.At
			if len(day) >= 10 {
				day = day[:10]
			}
			switch e.Type {
			case "submission":
				fmt.Fprintf(
					&w,
					"\n### Round %d: submitted by %s (%s)\n\n",
					e.Round,
					strings.ToLower(who),
					day,
				)
				if e.Body != "" {
					w.WriteString(strings.TrimSpace(e.Body) + "\n")
				}
			case "taken-back":
				fmt.Fprintf(&w, "\n%s took the card back for changes (%s).\n", who, day)
			case "review":
				verdict := map[string]string{"comment": "Commented", "request_changes": "Requested changes", "accept": "Accepted"}[e.Verdict]
				fmt.Fprintf(&w, "\n### %s (%s, %s)\n\n", verdict, strings.ToLower(who), day)
				if e.Body != "" {
					w.WriteString(strings.TrimSpace(e.Body) + "\n\n")
				}
				for _, th := range e.Threads {
					state := "open"
					if th.ResolvedAt != nil {
						state = "resolved"
					}
					fmt.Fprintf(&w, "- [%s] %s\n", state, quoteBlock(th.Body))
					for _, r := range th.Replies {
						fmt.Fprintf(
							&w,
							"  - %s: %s\n",
							strings.ToLower(
								map[string]string{"agent": "Agent", "user": "User"}[r.Author],
							),
							quoteBlock(r.Body),
						)
					}
				}
			}
		}
	}
	return w.String()
}

// quoteBlock keeps multi-line comments inside their list item.
func quoteBlock(s string) string {
	return strings.ReplaceAll(strings.TrimSpace(s), "\n", "\n    ")
}

func tableCell(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "|", "\\|"), "\n", " ")
}

func progress(c *store.Card) string {
	if len(c.Checklist) == 0 {
		return ""
	}
	done := 0
	for _, i := range c.Checklist {
		if i.Done {
			done++
		}
	}
	return fmt.Sprintf("%d/%d", done, len(c.Checklist))
}

func deref(p *string, def string) string {
	if p == nil {
		return def
	}
	return *p
}

// OpenAsset opens an attachment's stored file.
type OpenAsset func(id int64) (io.ReadCloser, error)

// WriteZip writes files into a zip archive.
func WriteZip(w io.Writer, files []File, open OpenAsset) error {
	zw := zip.NewWriter(w)
	for _, f := range files {
		fw, err := zw.Create(f.Path)
		if err != nil {
			return err
		}
		if err := writeFile(fw, f, open); err != nil {
			return err
		}
	}
	return zw.Close()
}

// WriteDir writes files under dir (usually a repository root), replacing the board's folder
// so cards that were deleted or moved do not linger.
func WriteDir(dir string, files []File, open OpenAsset) error {
	if len(files) == 0 {
		return nil
	}
	boardDir := filepath.Join(dir, filepath.FromSlash(path.Dir(files[0].Path)))
	if err := os.RemoveAll(boardDir); err != nil {
		return err
	}
	for _, f := range files {
		p := filepath.Join(dir, filepath.FromSlash(f.Path))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		out, err := os.Create(p)
		if err != nil {
			return err
		}
		err = writeFile(out, f, open)
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func writeFile(w io.Writer, f File, open OpenAsset) error {
	if f.Asset == nil {
		_, err := io.WriteString(w, f.Content)
		return err
	}
	r, err := open(f.Asset.ID)
	if err != nil {
		return fmt.Errorf("image %d: %w", f.Asset.ID, err)
	}
	defer r.Close()
	_, err = io.Copy(w, r)
	return err
}
