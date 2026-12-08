package store

import "database/sql"

// InsertEvent stores e and fills its ID.
func (t *Tx) InsertEvent(e *Event) error {
	res, err := t.exec(`INSERT INTO events (board_id, card_id, type, actor, payload_json, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		nullInt64(e.BoardID), nullInt64(e.CardID), e.Type, e.Actor, e.Payload, e.CreatedAt)
	if err != nil {
		return err
	}
	e.ID, err = res.LastInsertId()
	return err
}

// EventsAfter returns up to limit events with an id above after, optionally for one board.
func (t *Tx) EventsAfter(after int64, boardID *int64, limit int) ([]*Event, error) {
	q := `SELECT e.id, e.board_id, COALESCE(b.slug, ''), e.card_id, e.type, e.actor, e.payload_json, e.created_at
		FROM events e LEFT JOIN boards b ON b.id = e.board_id WHERE e.id > ?`
	args := []any{after}
	if boardID != nil {
		q += ` AND e.board_id = ?`
		args = append(args, *boardID)
	}
	q += ` ORDER BY e.id LIMIT ?`
	args = append(args, limit)
	rows, err := t.query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Event
	for rows.Next() {
		var e Event
		var board, card sql.NullInt64
		if err := rows.Scan(&e.ID, &board, &e.Board, &card, &e.Type, &e.Actor, &e.Payload, &e.CreatedAt); err != nil {
			return nil, err
		}
		e.BoardID, e.CardID = int64Ptr(board), int64Ptr(card)
		out = append(out, &e)
	}
	return out, rows.Err()
}
