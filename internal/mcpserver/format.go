package mcpserver

import (
	"fmt"
	"strings"

	"nakaban/internal/store"
)

// The agent reads plain text: compact, with every id it needs for the next call.

// cardLine is one card in a list: "AK-3 [in-progress] Title · checklist 2/5 · 1 open comment".
func cardLine(c *store.Card) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s [%s] %s", c.Ref, c.Status, c.Title)
	if n := len(c.Checklist); n > 0 {
		done := 0
		for _, i := range c.Checklist {
			if i.Done {
				done++
			}
		}
		fmt.Fprintf(&b, " · checklist %d/%d", done, n)
	}
	if c.OpenThreads > 0 {
		fmt.Fprintf(
			&b,
			" · %s",
			plural(c.OpenThreads, "open review comment", "open review comments"),
		)
	}
	if c.OpenComments > 0 {
		fmt.Fprintf(&b, " · %s", plural(c.OpenComments, "open comment", "open comments"))
	}
	if c.ReviewState == "changes_requested" && c.Status == "in-progress" {
		b.WriteString(" · changes requested")
	}
	if c.Attention != nil {
		b.WriteString(" · waiting for the user")
	}
	return b.String()
}

// cardText is the full card: description, checklist with ids and the review with thread ids.
func cardText(c *store.Card) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s %s\n\n", c.Ref, c.Title)
	fmt.Fprintf(&b, "Status: %s", c.Status)
	if c.ReviewRound > 0 {
		fmt.Fprintf(
			&b,
			" · review round %d (%s)",
			c.ReviewRound,
			strings.ReplaceAll(c.ReviewState, "_", " "),
		)
	}
	fmt.Fprintf(&b, " · created by %s\n", c.CreatedBy)
	if c.Attention != nil {
		fmt.Fprintf(&b, "You flagged that you are waiting for the user: %s\n", c.Attention.Message)
	}

	b.WriteString("\n## Description\n\n")
	if strings.TrimSpace(c.Description) == "" {
		b.WriteString("(none)\n")
	} else {
		b.WriteString(c.Description + "\n")
	}

	b.WriteString("\n## Checklist\n\n")
	if len(c.Checklist) == 0 {
		b.WriteString("(empty)\n")
	}
	for _, i := range c.Checklist {
		mark := " "
		if i.Done {
			mark = "x"
		}
		fmt.Fprintf(&b, "- [%s] %s (item %d)\n", mark, i.Text, i.ID)
	}

	if len(c.Files) > 0 {
		b.WriteString("\n## Images\n\n")
		for _, f := range c.Files {
			fmt.Fprintf(&b, "- /files/%d %s (%dx%d)\n", f.ID, f.Name, f.Width, f.Height)
		}
	}

	if len(c.Comments) > 0 {
		b.WriteString("\n## Comments\n")
		for _, th := range c.Comments {
			who := map[string]string{"agent": "you", "user": "the user"}[th.Author]
			if th.ResolvedAt != nil {
				fmt.Fprintf(
					&b,
					"\n- Thread %d (resolved, added by %s): %s\n",
					th.ID,
					who,
					firstLine(th.Body),
				)
				continue
			}
			fmt.Fprintf(&b, "\n- Thread %d (OPEN, added by %s):\n%s\n", th.ID, who, indent(th.Body))
			writeReplies(&b, th)
		}
	}

	if len(c.Timeline) > 0 {
		b.WriteString("\n## Review\n")
		for _, e := range c.Timeline {
			writeTimelineEntry(&b, e)
		}
	}
	return b.String()
}

func writeTimelineEntry(b *strings.Builder, e *store.TimelineEntry) {
	who := map[string]string{"agent": "You (agent)", "user": "The user"}[e.Author]
	switch e.Type {
	case "submission":
		fmt.Fprintf(b, "\n### Round %d: %s submitted for review (%s)\n", e.Round, who, e.At)
		if e.Body != "" {
			b.WriteString("\n" + e.Body + "\n")
		}
	case "taken-back":
		fmt.Fprintf(b, "\n%s took the card back to make changes (%s)\n", who, e.At)
	case "review":
		verdict := map[string]string{"comment": "commented", "request_changes": "requested changes", "accept": "accepted"}[e.Verdict]
		fmt.Fprintf(b, "\n### %s %s (%s)\n", who, verdict, e.At)
		if e.Body != "" {
			b.WriteString("\n" + e.Body + "\n")
		}
		for _, th := range e.Threads {
			if th.ResolvedAt != nil {
				fmt.Fprintf(b, "\n- Thread %d (resolved): %s\n", th.ID, firstLine(th.Body))
				continue
			}
			fmt.Fprintf(b, "\n- Thread %d (OPEN):\n%s\n", th.ID, indent(th.Body))
			writeReplies(b, th)
		}
	}
}

func writeReplies(b *strings.Builder, th *store.Thread) {
	for _, r := range th.Replies {
		fmt.Fprintf(
			b,
			"  - reply from %s:\n%s\n",
			map[string]string{"agent": "you", "user": "the user"}[r.Author],
			indent(indent(r.Body)),
		)
	}
}

func openThreads(c *store.Card) []*store.Thread {
	var out []*store.Thread
	for _, e := range c.Timeline {
		for _, th := range e.Threads {
			if th.ResolvedAt == nil {
				out = append(out, th)
			}
		}
	}
	return out
}

func indent(s string) string {
	return "    " + strings.ReplaceAll(strings.TrimSpace(s), "\n", "\n    ")
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(strings.TrimSpace(s), "\n")
	return s
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
