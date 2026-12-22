package store

import "database/sql"

const boardColumns = `id, slug, name, description, key, next_number, created_at, archived_at`

func scanBoard(row interface{ Scan(...any) error }) (*Board, error) {
	var b Board
	var archived sql.NullString
	if err := row.Scan(&b.ID, &b.Slug, &b.Name, &b.Description, &b.Key, &b.NextNumber, &b.CreatedAt, &archived); err != nil {
		return nil, notFound(err)
	}
	b.ArchivedAt = strPtr(archived)
	return &b, nil
}

// CreateBoard inserts b and fills its ID.
func (t *Tx) CreateBoard(b *Board) error {
	res, err := t.exec(
		`INSERT INTO boards (slug, name, description, key, next_number, created_at) VALUES (?, ?, ?, ?, 1, ?)`,
		b.Slug,
		b.Name,
		b.Description,
		b.Key,
		b.CreatedAt,
	)
	if err != nil {
		return err
	}
	b.ID, err = res.LastInsertId()
	b.NextNumber = 1
	return err
}

// BoardBySlug returns a board that is not archived.
func (t *Tx) BoardBySlug(slug string) (*Board, error) {
	return scanBoard(
		t.queryRow(
			`SELECT `+boardColumns+` FROM boards WHERE slug = ? AND archived_at IS NULL`,
			slug,
		),
	)
}

// BoardByID returns a board, archived or not.
func (t *Tx) BoardByID(id int64) (*Board, error) {
	return scanBoard(t.queryRow(`SELECT `+boardColumns+` FROM boards WHERE id = ?`, id))
}

// BoardByKey returns a board that is not archived.
func (t *Tx) BoardByKey(key string) (*Board, error) {
	return scanBoard(
		t.queryRow(
			`SELECT `+boardColumns+` FROM boards WHERE key = ? AND archived_at IS NULL`,
			key,
		),
	)
}

// ListBoards returns boards that are not archived, oldest first.
func (t *Tx) ListBoards() ([]*Board, error) {
	rows, err := t.query(
		`SELECT ` + boardColumns + ` FROM boards WHERE archived_at IS NULL ORDER BY id`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Board
	for rows.Next() {
		b, err := scanBoard(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// UpdateBoard saves name and description.
func (t *Tx) UpdateBoard(b *Board) error {
	_, err := t.exec(
		`UPDATE boards SET name = ?, description = ? WHERE id = ?`,
		b.Name,
		b.Description,
		b.ID,
	)
	return err
}

// ArchiveBoard hides a board. Its slug and key stay reserved.
func (t *Tx) ArchiveBoard(id int64, at string) error {
	_, err := t.exec(`UPDATE boards SET archived_at = ? WHERE id = ?`, at, id)
	return err
}

// TakeCardNumber reserves the next card number on a board.
func (t *Tx) TakeCardNumber(boardID int64) (int64, error) {
	var n int64
	err := t.queryRow(`UPDATE boards SET next_number = next_number + 1 WHERE id = ? RETURNING next_number - 1`, boardID).
		Scan(&n)
	return n, err
}

// BoardCounts is the number of cards per status, plus the attention count.
type BoardCounts struct {
	Counts    map[string]int `json:"counts"`
	Attention int            `json:"attention"`
	Review    int            `json:"review"`
	// Comments counts open comments where the agent spoke last.
	Comments int    `json:"comments"`
	LastAt   string `json:"lastAt"`
}

// CountCards counts the backlog plus the cards of sprintID (nil = cards outside any sprint).
func (t *Tx) CountCards(boardID int64, sprintID *int64) (*BoardCounts, error) {
	c := &BoardCounts{
		Counts: map[string]int{
			"backlog":     0,
			"todo":        0,
			"in-progress": 0,
			"accepting":   0,
			"finished":    0,
		},
	}
	rows, err := t.query(
		`SELECT status, COUNT(*) FROM cards WHERE board_id = ? AND (status = 'backlog' OR sprint_id IS ?) GROUP BY status`,
		boardID,
		nullInt64(sprintID),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var status string
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			return nil, err
		}
		c.Counts[status] = n
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var last sql.NullString
	err = t.queryRow(`SELECT
			COALESCE(SUM(attention_message IS NOT NULL), 0),
			COALESCE(SUM(status = 'accepting'), 0),
			MAX(updated_at)
		FROM cards WHERE board_id = ?`, boardID).Scan(&c.Attention, &c.Review, &last)
	if err != nil {
		return nil, err
	}
	c.LastAt = last.String
	err = t.queryRow(`SELECT COUNT(*) FROM comments q JOIN cards c ON c.id = q.card_id
		WHERE c.board_id = ? AND q.review_id IS NULL AND q.thread_id = q.id AND q.resolved_at IS NULL
		AND (SELECT m.author FROM comments m WHERE m.thread_id = q.id ORDER BY m.id DESC LIMIT 1) = 'agent'`, boardID).Scan(&c.Comments)
	return c, err
}
