package mcpserver

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"nakaban/internal/export"
	"nakaban/internal/service"
	"nakaban/internal/store"
)

// Limits for images returned by get_card, so one call stays a reasonable size.
const (
	maxImages     = 6
	maxImageBytes = 2 << 20
)

type (
	noInput   struct{}
	cardInput struct {
		Card string `json:"card" jsonschema:"card id, e.g. AK-12"`
	}
	listInput struct {
		Status string `json:"status,omitempty" jsonschema:"only cards in this column: backlog, todo, in-progress, accepting or finished"`
	}
	createInput struct {
		Title       string   `json:"title"                 jsonschema:"short imperative title"`
		Description string   `json:"description,omitempty" jsonschema:"markdown: what and why, acceptance criteria"`
		Checklist   []string `json:"checklist,omitempty"   jsonschema:"planned steps"`
	}
	updateInput struct {
		Card        string  `json:"card"                  jsonschema:"card id, e.g. AK-12"`
		Title       *string `json:"title,omitempty"       jsonschema:"new title"`
		Description *string `json:"description,omitempty" jsonschema:"new markdown description (replaces the old one)"`
	}
	checklistAddInput struct {
		Card  string   `json:"card"  jsonschema:"card id, e.g. AK-12"`
		Items []string `json:"items" jsonschema:"steps to append"`
	}
	checklistUpdateInput struct {
		Item int64   `json:"item"           jsonschema:"checklist item id, from get_card"`
		Done *bool   `json:"done,omitempty" jsonschema:"tick or untick the step"`
		Text *string `json:"text,omitempty" jsonschema:"new text"`
	}
	submitInput struct {
		Card    string `json:"card"    jsonschema:"card id, e.g. AK-12"`
		Summary string `json:"summary" jsonschema:"markdown: what changed, how to check it, anything left out; link images as ![name](/files/ID)"`
	}
	commentInput struct {
		Card    string `json:"card"    jsonschema:"card id, e.g. AK-12"`
		Comment string `json:"comment" jsonschema:"markdown: one comment for the user"`
	}
	replyInput struct {
		Thread int64  `json:"thread" jsonschema:"thread id (review comment or question), from get_card"`
		Body   string `json:"body"   jsonschema:"markdown: what you changed, or your question"`
	}
	attentionInput struct {
		Card    string `json:"card"    jsonschema:"card id, e.g. AK-12"`
		Message string `json:"message" jsonschema:"the question you are asking the user in the terminal"`
	}
	exportInput struct {
		IncludeFinished *bool `json:"include_finished,omitempty" jsonschema:"export finished cards too (default true)"`
	}
	imageInput struct {
		Card string `json:"card"           jsonschema:"card id, e.g. AK-12"`
		Data string `json:"data_base64"    jsonschema:"the image file, base64-encoded (PNG, JPEG, GIF or WebP)"`
		Name string `json:"name,omitempty" jsonschema:"file name, e.g. login-form.png"`
	}
)

func (b *board) register(s *mcp.Server) {
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}
	add := func(name, desc string, ann *mcp.ToolAnnotations) *mcp.Tool {
		return &mcp.Tool{Name: name, Description: desc, Annotations: ann}
	}

	mcp.AddTool(
		s,
		add(
			"board_overview",
			"The board at a glance: the active sprint and its goal, what is approved in todo, your work in progress (changes requested first) and what waits for the user's review.",
			readOnly,
		),
		handler(b, "board_overview", b.overview),
	)
	mcp.AddTool(
		s,
		add(
			"list_cards",
			"List the backlog and the active sprint's cards, optionally one column.",
			readOnly,
		),
		handler(b, "list_cards", b.listCards),
	)
	mcp.AddTool(
		s,
		add(
			"get_card",
			"Everything about a card: description, checklist with item ids, review rounds and comment threads with ids, and its images.",
			readOnly,
		),
		handler(b, "get_card", b.getCard),
	)
	mcp.AddTool(
		s,
		add(
			"next_card",
			"Suggest what to work on: a card with changes requested first, then the top of todo. Does not start it.",
			readOnly,
		),
		handler(b, "next_card", b.nextCard),
	)

	mcp.AddTool(
		s,
		add(
			"create_card",
			"Propose new work. The card goes to the backlog; the user moves it to todo when it is approved.",
			nil,
		),
		handler(b, "create_card", b.createCard),
	)
	mcp.AddTool(s, add("update_card", "Change a card's title or description.", nil),
		handler(b, "update_card", b.updateCard))
	mcp.AddTool(s, add("start_card", "Start an approved card: todo → in-progress.", nil),
		handler(b, "start_card", b.startCard))
	mcp.AddTool(s, add("release_card", "Stop working on a card for now: in-progress → todo.", nil),
		handler(b, "release_card", b.releaseCard))
	mcp.AddTool(
		s,
		add(
			"submit_for_review",
			"Hand finished work to the user: in-progress → accepting, with a summary.",
			nil,
		),
		handler(b, "submit_for_review", b.submit),
	)
	mcp.AddTool(
		s,
		add(
			"take_back_for_changes",
			"Address the user's review comments: accepting → in-progress. Allowed only while the card has open comments; returns them.",
			nil,
		),
		handler(b, "take_back_for_changes", b.takeBack),
	)
	mcp.AddTool(
		s,
		add(
			"add_comment",
			"Ask the user something about a card, in any state but finished (e.g. a backlog card you proposed). It becomes a thread the user answers on the board; read the answer later with get_card. Use request_attention instead when you are blocked in the terminal right now.",
			nil,
		),
		handler(b, "add_comment", b.addComment),
	)
	mcp.AddTool(
		s,
		add(
			"reply_to_thread",
			"Answer a thread: a review comment (say what you changed) or a question. Only the user resolves threads.",
			nil,
		),
		handler(b, "reply_to_thread", b.reply),
	)

	mcp.AddTool(s, add("checklist_add", "Append steps to a card's checklist.", nil),
		handler(b, "checklist_add", b.checklistAdd))
	mcp.AddTool(s, add("checklist_update", "Tick, untick or reword one checklist step.", nil),
		handler(b, "checklist_update", b.checklistUpdate))
	mcp.AddTool(
		s,
		add(
			"attach_image",
			"Attach an image (e.g. a screenshot) to a card. Returns the markdown to put in the description, summary or a reply.",
			nil,
		),
		handler(b, "attach_image", b.attachImage),
	)

	mcp.AddTool(
		s,
		add(
			"export_board",
			"Snapshot the board as markdown files for the repository (.nakaban/<board>/…). Write each returned file as given; it replaces the folder's previous contents.",
			readOnly,
		),
		func(ctx context.Context, req *mcp.CallToolRequest, in exportInput) (*mcp.CallToolResult, any, error) {
			base := ""
			if req.Extra != nil {
				base = req.Extra.Header.Get(baseHeader)
			}
			return handler(
				b,
				"export_board",
				func(ctx context.Context, in exportInput) (*mcp.CallToolResult, error) {
					return b.export(ctx, in, base)
				},
			)(
				ctx,
				req,
				in,
			)
		},
	)

	mcp.AddTool(
		s,
		add(
			"request_attention",
			"Call right before you ask the user something in the terminal and wait: the board flags the card and notifies the user.",
			nil,
		),
		handler(b, "request_attention", b.requestAttention),
	)
	mcp.AddTool(
		s,
		add(
			"clear_attention",
			"Remove the waiting flag from a card (it also clears on your next change to the card).",
			nil,
		),
		handler(b, "clear_attention", b.clearAttention),
	)
}

// card loads a card and checks that it belongs to this board.
func (b *board) card(ctx context.Context, ref string) (*store.Card, error) {
	ref = strings.ToUpper(strings.TrimSpace(ref))
	c, err := b.svc.GetCard(ctx, ref)
	if err != nil {
		return nil, err
	}
	if c.Board != b.slug {
		return nil, refusal(
			"card %s belongs to another board; this connection works with the %q board only",
			ref,
			b.slug,
		)
	}
	return c, nil
}

func (b *board) view(ctx context.Context) (*service.BoardView, error) {
	return b.svc.GetBoard(ctx, b.slug, nil)
}

// ---------- reading ----------

func (b *board) overview(ctx context.Context, _ noInput) (*mcp.CallToolResult, error) {
	v, err := b.view(ctx)
	if err != nil {
		return nil, err
	}
	var out strings.Builder
	fmt.Fprintf(&out, "Board %q (%s)\n", v.Board.Name, v.Board.Slug)
	if v.Board.Description != "" {
		out.WriteString(v.Board.Description + "\n")
	}
	if sp := v.Viewing; sp != nil {
		fmt.Fprintf(&out, "\nActive sprint: %s", sp.Name)
		if sp.EndsOn != nil {
			fmt.Fprintf(&out, " (ends %s)", *sp.EndsOn)
		}
		out.WriteString("\n")
		if sp.Goal != "" {
			fmt.Fprintf(&out, "Sprint goal: %s\n", sp.Goal)
		}
	} else {
		out.WriteString("\nNo active sprint.\n")
	}

	by := map[string][]*store.Card{}
	for _, c := range v.Cards {
		by[c.Status] = append(by[c.Status], c)
	}
	sortCards := func(cs []*store.Card) {
		sort.SliceStable(cs, func(i, j int) bool { return cs[i].Position < cs[j].Position })
	}
	for _, cs := range by {
		sortCards(cs)
	}
	// Changes requested first among the work in progress.
	sort.SliceStable(by["in-progress"], func(i, j int) bool {
		return by["in-progress"][i].ReviewState == "changes_requested" &&
			by["in-progress"][j].ReviewState != "changes_requested"
	})

	section := func(title, empty string, cs []*store.Card) {
		fmt.Fprintf(&out, "\n%s:\n", title)
		if len(cs) == 0 {
			fmt.Fprintf(&out, "  %s\n", empty)
		}
		for _, c := range cs {
			fmt.Fprintf(&out, "  %s\n", cardLine(c))
		}
	}
	section("In progress (yours)", "nothing", by["in-progress"])
	section(
		"Todo (approved, take from the top)",
		"nothing approved; propose work with create_card or ask the user",
		by["todo"],
	)
	section("Accepting (waiting for the user's review)", "nothing", by["accepting"])
	fmt.Fprintf(
		&out,
		"\nBacklog: %d proposed, not approved yet. Finished in this sprint: %d.\n",
		len(by["backlog"]),
		len(by["finished"]),
	)
	return text("%s", out.String()), nil
}

func (b *board) listCards(ctx context.Context, in listInput) (*mcp.CallToolResult, error) {
	v, err := b.view(ctx)
	if err != nil {
		return nil, err
	}
	order := map[string]int{
		"backlog":     0,
		"todo":        1,
		"in-progress": 2,
		"accepting":   3,
		"finished":    4,
	}
	if _, ok := order[in.Status]; in.Status != "" && !ok {
		return nil, refusal(
			"unknown status %q; use backlog, todo, in-progress, accepting or finished",
			in.Status,
		)
	}
	cards := v.Cards[:0:0]
	for _, c := range v.Cards {
		if in.Status == "" || c.Status == in.Status {
			cards = append(cards, c)
		}
	}
	sort.SliceStable(cards, func(i, j int) bool {
		if cards[i].Status != cards[j].Status {
			return order[cards[i].Status] < order[cards[j].Status]
		}
		return cards[i].Position < cards[j].Position
	})
	if len(cards) == 0 {
		return text("No cards."), nil
	}
	lines := make([]string, len(cards))
	for i, c := range cards {
		lines[i] = cardLine(c)
	}
	return text("%s", strings.Join(lines, "\n")), nil
}

func (b *board) getCard(ctx context.Context, in cardInput) (*mcp.CallToolResult, error) {
	c, err := b.card(ctx, in.Card)
	if err != nil {
		return nil, err
	}
	res := text("%s", cardText(c))
	res.Content = append(res.Content, b.images(ctx, c)...)
	return res, nil
}

// images returns the card's newest images as image content, within the size limits.
func (b *board) images(ctx context.Context, c *store.Card) []mcp.Content {
	var out []mcp.Content
	var skipped []string
	for i := len(c.Files) - 1; i >= 0; i-- {
		f := c.Files[i]
		if len(out) >= maxImages || f.Size > maxImageBytes {
			skipped = append(skipped, fmt.Sprintf("/files/%d", f.ID))
			continue
		}
		file, err := b.svc.OpenFile(ctx, f.ID)
		if err != nil {
			continue
		}
		data, err := os.ReadFile(file.Path)
		if err != nil {
			b.log.Error("read attachment", "id", f.ID, "err", err)
			continue
		}
		out = append(
			out,
			&mcp.TextContent{Text: fmt.Sprintf("Image /files/%d %s:", f.ID, f.Name)},
			&mcp.ImageContent{Data: data, MIMEType: f.Mime},
		)
	}
	if len(skipped) > 0 {
		out = append(
			out,
			&mcp.TextContent{
				Text: "Not included (too large or too many): " + strings.Join(skipped, ", "),
			},
		)
	}
	return out
}

func (b *board) nextCard(ctx context.Context, _ noInput) (*mcp.CallToolResult, error) {
	v, err := b.view(ctx)
	if err != nil {
		return nil, err
	}
	var pick *store.Card
	var why string
	best := func(status string, ok func(*store.Card) bool) *store.Card {
		var found *store.Card
		for _, c := range v.Cards {
			if c.Status == status && ok(c) && (found == nil || c.Position < found.Position) {
				found = c
			}
		}
		return found
	}
	if pick = best("in-progress", func(c *store.Card) bool { return c.ReviewState == "changes_requested" }); pick != nil {
		why = "The user requested changes on this card; address its open comments, reply to each thread, then submit_for_review again."
	} else if pick = best("todo", func(*store.Card) bool { return true }); pick != nil {
		why = "This is the top approved card in todo. Call start_card to begin."
	} else {
		return text("Nothing to pick up: no changes requested and todo is empty. Propose work with create_card, or ask the user to approve cards from the backlog."), nil
	}
	c, err := b.card(ctx, pick.Ref)
	if err != nil {
		return nil, err
	}
	res := text("%s\n\n%s", why, cardText(c))
	res.Content = append(res.Content, b.images(ctx, c)...)
	return res, nil
}

// ---------- changing ----------

func (b *board) createCard(ctx context.Context, in createInput) (*mcp.CallToolResult, error) {
	c, err := b.svc.CreateCard(
		ctx,
		agent,
		b.slug,
		service.CardInput{Title: in.Title, Description: in.Description, Checklist: in.Checklist},
	)
	if err != nil {
		return nil, err
	}
	return text(
		"Created %s in the backlog. The user moves it to todo when it is approved.",
		c.Ref,
	), nil
}

func (b *board) updateCard(ctx context.Context, in updateInput) (*mcp.CallToolResult, error) {
	if in.Title == nil && in.Description == nil {
		return nil, refusal("give a new title or description")
	}
	c, err := b.card(ctx, in.Card)
	if err != nil {
		return nil, err
	}
	if _, err := b.svc.UpdateCard(ctx, agent, c.Ref, service.CardPatch{Title: in.Title, Description: in.Description}); err != nil {
		return nil, err
	}
	return text("Updated %s.", c.Ref), nil
}

func (b *board) move(ctx context.Context, ref, to string) (*store.Card, error) {
	c, err := b.card(ctx, ref)
	if err != nil {
		return nil, err
	}
	return b.svc.MoveCard(ctx, agent, c.Ref, to, "")
}

func (b *board) startCard(ctx context.Context, in cardInput) (*mcp.CallToolResult, error) {
	c, err := b.move(ctx, in.Card, "in-progress")
	if err != nil {
		return nil, err
	}
	return text(
		"%s is in progress. Keep its checklist current; call submit_for_review when done.\n\n%s",
		c.Ref,
		cardText(c),
	), nil
}

func (b *board) releaseCard(ctx context.Context, in cardInput) (*mcp.CallToolResult, error) {
	c, err := b.move(ctx, in.Card, "todo")
	if err != nil {
		return nil, err
	}
	return text("%s is back in todo.", c.Ref), nil
}

func (b *board) submit(ctx context.Context, in submitInput) (*mcp.CallToolResult, error) {
	if strings.TrimSpace(in.Summary) == "" {
		return nil, refusal("write a summary: what changed and how the user can check it")
	}
	c, err := b.card(ctx, in.Card)
	if err != nil {
		return nil, err
	}
	c, err = b.svc.SubmitForReview(ctx, agent, c.Ref, in.Summary)
	if err != nil {
		return nil, err
	}
	return text(
		"%s is waiting for the user's review (round %d). Only the user accepts it.",
		c.Ref,
		c.ReviewRound,
	), nil
}

func (b *board) takeBack(ctx context.Context, in cardInput) (*mcp.CallToolResult, error) {
	c, err := b.move(ctx, in.Card, "in-progress")
	if err != nil {
		return nil, err
	}
	var out strings.Builder
	fmt.Fprintf(
		&out,
		"%s is in progress again. Address these comments, reply to each thread with reply_to_thread, then submit_for_review:\n",
		c.Ref,
	)
	for _, th := range openThreads(c) {
		fmt.Fprintf(&out, "\n- Thread %d:\n%s\n", th.ID, indent(th.Body))
		for _, r := range th.Replies {
			fmt.Fprintf(
				&out,
				"  - reply from %s:\n%s\n",
				map[string]string{"agent": "you", "user": "the user"}[r.Author],
				indent(indent(r.Body)),
			)
		}
	}
	return text("%s", out.String()), nil
}

func (b *board) reply(ctx context.Context, in replyInput) (*mcp.CallToolResult, error) {
	ref, err := b.svc.CardOfThread(ctx, in.Thread)
	if err != nil {
		return nil, err
	}
	if _, err := b.card(ctx, ref); err != nil {
		return nil, err
	}
	if _, err := b.svc.ReplyToThread(ctx, agent, in.Thread, in.Body); err != nil {
		return nil, err
	}
	return text(
		"Replied in thread %d on %s. The user resolves it when satisfied.",
		in.Thread,
		ref,
	), nil
}

func (b *board) checklistAdd(
	ctx context.Context,
	in checklistAddInput,
) (*mcp.CallToolResult, error) {
	c, err := b.card(ctx, in.Card)
	if err != nil {
		return nil, err
	}
	c, err = b.svc.AddChecklistItems(ctx, agent, c.Ref, in.Items)
	if err != nil {
		return nil, err
	}
	return text("Checklist of %s:\n%s", c.Ref, checklistText(c)), nil
}

func (b *board) checklistUpdate(
	ctx context.Context,
	in checklistUpdateInput,
) (*mcp.CallToolResult, error) {
	if in.Done == nil && in.Text == nil {
		return nil, refusal("give done or text")
	}
	ref, err := b.svc.CardOfChecklistItem(ctx, in.Item)
	if err != nil {
		return nil, err
	}
	if _, err := b.card(ctx, ref); err != nil {
		return nil, err
	}
	c, err := b.svc.UpdateChecklistItem(
		ctx,
		agent,
		in.Item,
		service.ChecklistPatch{Done: in.Done, Text: in.Text},
	)
	if err != nil {
		return nil, err
	}
	return text("Checklist of %s:\n%s", c.Ref, checklistText(c)), nil
}

func checklistText(c *store.Card) string {
	var b strings.Builder
	for _, i := range c.Checklist {
		mark := " "
		if i.Done {
			mark = "x"
		}
		fmt.Fprintf(&b, "- [%s] %s (item %d)\n", mark, i.Text, i.ID)
	}
	return b.String()
}

func (b *board) attachImage(ctx context.Context, in imageInput) (*mcp.CallToolResult, error) {
	c, err := b.card(ctx, in.Card)
	if err != nil {
		return nil, err
	}
	raw := strings.TrimSpace(in.Data)
	if i := strings.Index(raw, ";base64,"); strings.HasPrefix(raw, "data:") && i > 0 {
		raw = raw[i+len(";base64,"):]
	}
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		if data, err = base64.RawStdEncoding.DecodeString(raw); err != nil {
			return nil, refusal("data_base64 is not valid base64")
		}
	}
	name := in.Name
	if name == "" {
		name = "image"
	}
	att, err := b.svc.AddImage(ctx, agent, c.Ref, name, bytes.NewReader(data), b.opt.MaxUpload)
	if err != nil {
		return nil, err
	}
	return text(
		"Attached to %s as /files/%d. Show it with: ![%s](/files/%d)",
		c.Ref,
		att.ID,
		strings.NewReplacer("[", "", "]", "").Replace(att.Name),
		att.ID,
	), nil
}

func (b *board) addComment(ctx context.Context, in commentInput) (*mcp.CallToolResult, error) {
	c, err := b.card(ctx, in.Card)
	if err != nil {
		return nil, err
	}
	_, id, err := b.svc.AddComment(ctx, agent, c.Ref, in.Comment)
	if err != nil {
		return nil, err
	}
	return text(
		"Asked on %s as thread %d. The user answers on the board; check with get_card before you rely on the answer.",
		c.Ref,
		id,
	), nil
}

func (b *board) requestAttention(
	ctx context.Context,
	in attentionInput,
) (*mcp.CallToolResult, error) {
	c, err := b.card(ctx, in.Card)
	if err != nil {
		return nil, err
	}
	if _, err := b.svc.SetAttention(ctx, agent, c.Ref, in.Message); err != nil {
		return nil, err
	}
	return text(
		"The board shows that %s is waiting for the user. Ask your question in the terminal now.",
		c.Ref,
	), nil
}

func (b *board) clearAttention(ctx context.Context, in cardInput) (*mcp.CallToolResult, error) {
	c, err := b.card(ctx, in.Card)
	if err != nil {
		return nil, err
	}
	if _, err := b.svc.ClearAttention(ctx, agent, c.Ref); err != nil {
		return nil, err
	}
	return text("Cleared the waiting flag on %s.", c.Ref), nil
}

func (b *board) export(
	ctx context.Context,
	in exportInput,
	base string,
) (*mcp.CallToolResult, error) {
	snap, err := b.svc.Snapshot(ctx, b.slug)
	if err != nil {
		return nil, err
	}
	finished := in.IncludeFinished == nil || *in.IncludeFinished
	files := export.Build(snap, export.Options{IncludeFinished: finished, BaseURL: base})
	dir := export.Root + "/" + b.slug
	var out strings.Builder
	fmt.Fprintf(
		&out,
		"Write these %d files relative to the repository root. First delete %s/ so removed cards disappear. Images stay on the nakaban server and are linked by URL.\n",
		len(files),
		dir,
	)
	res := text("%s", out.String())
	for _, f := range files {
		res.Content = append(
			res.Content,
			&mcp.TextContent{Text: "=== " + f.Path + " ===\n" + f.Content},
		)
	}
	return res, nil
}
