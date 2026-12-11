package store

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
)

const cardSelect = `SELECT c.id, b.key, c.board_id, b.slug, c.sprint_id, c.number, c.title, c.description_md, c.status,
	c.position, c.created_by, c.review_state, c.review_round, c.attention_message, c.attention_since,
	c.created_at, c.updated_at, c.started_at, c.submitted_at, c.finished_at,
	(SELECT COUNT(*) FROM comments m WHERE m.card_id = c.id AND m.review_id IS NOT NULL AND m.resolved_at IS NULL),
	(SELECT COUNT(*) FROM comments m WHERE m.card_id = c.id AND m.review_id IS NULL AND m.thread_id = m.id AND m.resolved_at IS NULL)
	FROM cards c JOIN boards b ON b.id = c.board_id`

func scanCard(row interface{ Scan(...any) error }) (*Card, error) {
	var c Card
	var key string
	var sprint sql.NullInt64
	var attMsg, attSince, started, submitted, finished sql.NullString
	err := row.Scan(
		&c.ID,
		&key,
		&c.BoardID,
		&c.Board,
		&sprint,
		&c.Number,
		&c.Title,
		&c.Description,
		&c.Status,
		&c.Position,
		&c.CreatedBy,
		&c.ReviewState,
		&c.ReviewRound,
		&attMsg,
		&attSince,
		&c.CreatedAt,
		&c.UpdatedAt,
		&started,
		&submitted,
		&finished,
		&c.OpenThreads,
		&c.OpenComments,
	)
	if err != nil {
		return nil, notFound(err)
	}
	c.Ref = fmt.Sprintf("%s-%d", key, c.Number)
	c.SprintID = int64Ptr(sprint)
	if attMsg.Valid {
		c.Attention = &Attention{Message: attMsg.String, Since: attSince.String}
	}
	c.StartedAt, c.SubmittedAt, c.FinishedAt = strPtr(started), strPtr(submitted), strPtr(finished)
	c.Checklist = []ChecklistItem{}
	c.Files = []Attachment{}
	c.Timeline = []*TimelineEntry{}
	c.Comments = []*Thread{}
	return &c, nil
}

// ParseRef splits "AK-12" into key and number.
func ParseRef(ref string) (string, int64, bool) {
	i := strings.LastIndex(ref, "-")
	if i <= 0 {
		return "", 0, false
	}
	n, err := strconv.ParseInt(ref[i+1:], 10, 64)
	if err != nil || n <= 0 {
		return "", 0, false
	}
	return strings.ToUpper(ref[:i]), n, true
}

// CardByRef finds a card by its public id ("AK-12") on a board that is not archived.
func (t *Tx) CardByRef(ref string) (*Card, error) {
	key, n, ok := ParseRef(ref)
	if !ok {
		return nil, ErrNotFound
	}
	return scanCard(
		t.queryRow(
			cardSelect+` WHERE b.key = ? AND c.number = ? AND b.archived_at IS NULL`,
			key,
			n,
		),
	)
}

// CardByID finds a card by its row id.
func (t *Tx) CardByID(id int64) (*Card, error) {
	return scanCard(t.queryRow(cardSelect+` WHERE c.id = ?`, id))
}

// ListCards returns the backlog plus the cards of sprintID (nil = cards outside any sprint),
// ordered by column and position, with checklists.
func (t *Tx) ListCards(boardID int64, sprintID *int64, withBacklog bool) ([]*Card, error) {
	q := cardSelect + ` WHERE c.board_id = ? AND ((c.status != 'backlog' AND c.sprint_id IS ?)`
	if withBacklog {
		q += ` OR c.status = 'backlog'`
	}
	q += `) ORDER BY c.status, c.position`
	rows, err := t.query(q, boardID, nullInt64(sprintID))
	if err != nil {
		return nil, err
	}
	var cards []*Card
	for rows.Next() {
		c, err := scanCard(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		cards = append(cards, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return cards, t.loadDetails(cards)
}

// loadDetails fills the checklists and files of cards.
func (t *Tx) loadDetails(cards []*Card) error {
	if err := t.attachChecklists(cards); err != nil {
		return err
	}
	if err := t.attachTimelines(cards); err != nil {
		return err
	}
	return t.attachFiles(cards)
}

// CardsInSprint returns every card of a sprint, whatever its status.
func (t *Tx) CardsInSprint(sprintID int64) ([]*Card, error) {
	rows, err := t.query(
		cardSelect+` WHERE c.sprint_id = ? ORDER BY c.status, c.position`,
		sprintID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cards []*Card
	for rows.Next() {
		c, err := scanCard(rows)
		if err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, rows.Err()
}

// InsertCard inserts c and fills its ID and Ref.
func (t *Tx) InsertCard(c *Card) error {
	if c.ReviewState == "" {
		c.ReviewState = "none"
	}
	res, err := t.exec(
		`INSERT INTO cards (board_id, sprint_id, number, title, description_md, status, position, created_by,
			review_state, review_round, created_at, updated_at, started_at, submitted_at, finished_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.BoardID,
		nullInt64(c.SprintID),
		c.Number,
		c.Title,
		c.Description,
		c.Status,
		c.Position,
		c.CreatedBy,
		c.ReviewState,
		c.ReviewRound,
		c.CreatedAt,
		c.UpdatedAt,
		nullString(c.StartedAt),
		nullString(c.SubmittedAt),
		nullString(c.FinishedAt),
	)
	if err != nil {
		return err
	}
	c.ID, err = res.LastInsertId()
	return err
}

// SaveCard writes every mutable field of c.
func (t *Tx) SaveCard(c *Card) error {
	var attMsg, attSince *string
	if c.Attention != nil {
		attMsg, attSince = &c.Attention.Message, &c.Attention.Since
	}
	_, err := t.exec(
		`UPDATE cards SET sprint_id = ?, title = ?, description_md = ?, status = ?, position = ?,
			review_state = ?, review_round = ?, attention_message = ?, attention_since = ?,
			updated_at = ?, started_at = ?, submitted_at = ?, finished_at = ?
		WHERE id = ?`,
		nullInt64(c.SprintID),
		c.Title,
		c.Description,
		c.Status,
		c.Position,
		c.ReviewState,
		c.ReviewRound,
		nullString(attMsg),
		nullString(attSince),
		c.UpdatedAt,
		nullString(c.StartedAt),
		nullString(c.SubmittedAt),
		nullString(c.FinishedAt),
		c.ID,
	)
	return err
}

// DeleteCard removes a card with its checklist, reviews and attachments rows.
func (t *Tx) DeleteCard(id int64) error {
	_, err := t.exec(`DELETE FROM cards WHERE id = ?`, id)
	return err
}

// PositionRef is a card id with its position, used to place a card between neighbours.
type PositionRef struct {
	ID       int64
	Position float64
}

// ColumnPositions returns the positions in one column of a board (backlog ignores sprints).
func (t *Tx) ColumnPositions(boardID int64, status string, sprintID *int64) ([]PositionRef, error) {
	q := `SELECT id, position FROM cards WHERE board_id = ? AND status = ?`
	args := []any{boardID, status}
	if status != "backlog" {
		q += ` AND sprint_id IS ?`
		args = append(args, nullInt64(sprintID))
	}
	rows, err := t.query(q+` ORDER BY position`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PositionRef
	for rows.Next() {
		var p PositionRef
		if err := rows.Scan(&p.ID, &p.Position); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// ClearAttentionOnBoard removes the attention flag from every card of a board and returns the cleared card ids.
func (t *Tx) ClearAttentionOnBoard(boardID int64, at string) ([]int64, error) {
	rows, err := t.query(
		`UPDATE cards SET attention_message = NULL, attention_since = NULL, updated_at = ?
		WHERE board_id = ? AND attention_message IS NOT NULL RETURNING id`,
		at,
		boardID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// AllCards returns every card of a board, whatever its sprint, with checklists, files and
// review timelines, ordered by number.
func (t *Tx) AllCards(boardID int64) ([]*Card, error) {
	rows, err := t.query(cardSelect+` WHERE c.board_id = ? ORDER BY c.number`, boardID)
	if err != nil {
		return nil, err
	}
	var cards []*Card
	for rows.Next() {
		c, err := scanCard(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		cards = append(cards, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return cards, t.loadDetails(cards)
}
