package store

import (
	"database/sql"
	"strings"
)

// TimelineEntry is one step of a card's review history: a submission (with the summary of
// what was done), a review (with a verdict and comment threads) or a "taken back" marker.
type TimelineEntry struct {
	ID      int64     `json:"id"`
	CardID  int64     `json:"-"`
	Type    string    `json:"type"`
	Author  string    `json:"author"`
	Verdict string    `json:"verdict,omitempty"`
	Body    string    `json:"body"`
	Round   int       `json:"round"`
	At      string    `json:"at"`
	Threads []*Thread `json:"threads"`
}

// Thread is a review comment with its replies. Only the user resolves it.
type Thread struct {
	ID         int64    `json:"id"`
	CardID     int64    `json:"-"`
	ReviewID   int64    `json:"-"`
	Author     string   `json:"author"`
	Body       string   `json:"body"`
	At         string   `json:"at"`
	ResolvedAt *string  `json:"resolvedAt"`
	Replies    []*Reply `json:"replies"`
}

// Reply is an answer in a thread.
type Reply struct {
	ID     int64  `json:"id"`
	Author string `json:"author"`
	Body   string `json:"body"`
	At     string `json:"at"`
}

// InsertTimeline adds a timeline entry and returns its id. verdict is empty except for reviews.
func (t *Tx) InsertTimeline(
	cardID int64,
	kind, author, verdict, body string,
	round int,
	at string,
) (int64, error) {
	var v *string
	if verdict != "" {
		v = &verdict
	}
	res, err := t.exec(
		`INSERT INTO reviews (card_id, kind, author, verdict, body_md, round, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		cardID,
		kind,
		author,
		nullString(v),
		body,
		round,
		at,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// InsertThread starts a thread on a review.
func (t *Tx) InsertThread(cardID, reviewID int64, author, body, at string) (int64, error) {
	res, err := t.exec(
		`INSERT INTO comments (card_id, review_id, author, body_md, created_at) VALUES (?, ?, ?, ?, ?)`,
		cardID,
		reviewID,
		author,
		body,
		at,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	_, err = t.exec(`UPDATE comments SET thread_id = id WHERE id = ?`, id)
	return id, err
}

// InsertReply adds a reply to a thread.
func (t *Tx) InsertReply(cardID, threadID int64, author, body, at string) error {
	_, err := t.exec(
		`INSERT INTO comments (card_id, thread_id, author, body_md, created_at) VALUES (?, ?, ?, ?, ?)`,
		cardID,
		threadID,
		author,
		body,
		at,
	)
	return err
}

// ThreadByID returns the root comment of a thread, without replies.
func (t *Tx) ThreadByID(id int64) (*Thread, error) {
	var th Thread
	var resolved sql.NullString
	var review sql.NullInt64
	err := t.queryRow(`SELECT id, card_id, review_id, author, body_md, created_at, resolved_at FROM comments
		WHERE id = ? AND thread_id = id`, id).
		Scan(&th.ID, &th.CardID, &review, &th.Author, &th.Body, &th.At, &resolved)
	if err != nil {
		return nil, notFound(err)
	}
	th.ReviewID = review.Int64
	th.ResolvedAt = strPtr(resolved)
	return &th, nil
}

// ResolveThread marks a thread resolved.
func (t *Tx) ResolveThread(id int64, at string) error {
	_, err := t.exec(`UPDATE comments SET resolved_at = ? WHERE id = ? AND thread_id = id`, at, id)
	return err
}

func inList(n int) string { return "(?" + strings.Repeat(",?", n-1) + ")" }

func (t *Tx) attachTimelines(cards []*Card) error {
	if len(cards) == 0 {
		return nil
	}
	byCard := make(map[int64]*Card, len(cards))
	args := make([]any, 0, len(cards))
	for _, c := range cards {
		byCard[c.ID] = c
		args = append(args, c.ID)
	}

	entries := map[int64]*TimelineEntry{}
	rows, err := t.query(
		`SELECT id, card_id, kind, author, COALESCE(verdict, ''), body_md, round, created_at FROM reviews
		WHERE card_id IN `+inList(
			len(args),
		)+` ORDER BY card_id, id`,
		args...)
	if err != nil {
		return err
	}
	for rows.Next() {
		e := &TimelineEntry{Threads: []*Thread{}}
		if err := rows.Scan(&e.ID, &e.CardID, &e.Type, &e.Author, &e.Verdict, &e.Body, &e.Round, &e.At); err != nil {
			rows.Close()
			return err
		}
		entries[e.ID] = e
		byCard[e.CardID].Timeline = append(byCard[e.CardID].Timeline, e)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	threads := map[int64]*Thread{}
	rows, err = t.query(
		`SELECT id, card_id, review_id, thread_id, author, body_md, created_at, resolved_at FROM comments
		WHERE card_id IN `+inList(
			len(args),
		)+` ORDER BY id`,
		args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, cardID int64
		var reviewID, threadID sql.NullInt64
		var author, body, at string
		var resolved sql.NullString
		if err := rows.Scan(&id, &cardID, &reviewID, &threadID, &author, &body, &at, &resolved); err != nil {
			return err
		}
		if threadID.Int64 == id {
			// A thread: of a review, or a comment when it has no review.
			th := &Thread{
				ID:         id,
				CardID:     cardID,
				ReviewID:   reviewID.Int64,
				Author:     author,
				Body:       body,
				At:         at,
				ResolvedAt: strPtr(resolved),
				Replies:    []*Reply{},
			}
			threads[id] = th
			if !reviewID.Valid {
				byCard[cardID].Comments = append(byCard[cardID].Comments, th)
			} else if e := entries[reviewID.Int64]; e != nil {
				e.Threads = append(e.Threads, th)
			}
		} else if th := threads[threadID.Int64]; th != nil {
			th.Replies = append(th.Replies, &Reply{ID: id, Author: author, Body: body, At: at})
		}
	}
	return rows.Err()
}

// InsertComment starts a thread outside the review.
func (t *Tx) InsertComment(cardID int64, author, body, at string) (int64, error) {
	res, err := t.exec(
		`INSERT INTO comments (card_id, review_id, author, body_md, created_at) VALUES (?, NULL, ?, ?, ?)`,
		cardID,
		author,
		body,
		at,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	_, err = t.exec(`UPDATE comments SET thread_id = id WHERE id = ?`, id)
	return id, err
}
