package store

import "database/sql"

// Notification tells the user that the agent did something that concerns them.
type Notification struct {
	ID      int64  `json:"id"`
	BoardID int64  `json:"-"`
	Board   string `json:"board"`
	CardID  *int64 `json:"-"`
	Card    string `json:"card"`
	Kind    string `json:"kind"`
	Text    string `json:"text"`
	At      string `json:"at"`
	Read    bool   `json:"read"`
}

// InsertNotification stores n and fills its ID.
func (t *Tx) InsertNotification(n *Notification) error {
	res, err := t.exec(`INSERT INTO notifications (board_id, card_id, kind, text, created_at) VALUES (?, ?, ?, ?, ?)`,
		n.BoardID, nullInt64(n.CardID), n.Kind, n.Text, n.At)
	if err != nil {
		return err
	}
	n.ID, err = res.LastInsertId()
	return err
}

// ListNotifications returns the newest notifications of boards that are not archived.
func (t *Tx) ListNotifications(unreadOnly bool, limit int) ([]*Notification, error) {
	q := `SELECT n.id, n.board_id, b.slug, n.card_id, COALESCE(b.key || '-' || c.number, ''), n.kind, n.text, n.created_at, n.read_at IS NOT NULL
		FROM notifications n JOIN boards b ON b.id = n.board_id LEFT JOIN cards c ON c.id = n.card_id
		WHERE b.archived_at IS NULL`
	if unreadOnly {
		q += ` AND n.read_at IS NULL`
	}
	rows, err := t.query(q+` ORDER BY n.id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*Notification{}
	for rows.Next() {
		var n Notification
		var card sql.NullInt64
		if err := rows.Scan(&n.ID, &n.BoardID, &n.Board, &card, &n.Card, &n.Kind, &n.Text, &n.At, &n.Read); err != nil {
			return nil, err
		}
		n.CardID = int64Ptr(card)
		out = append(out, &n)
	}
	return out, rows.Err()
}

// MarkNotificationRead marks one notification read; it reports whether it existed.
func (t *Tx) MarkNotificationRead(id int64, at string) (bool, error) {
	res, err := t.exec(`UPDATE notifications SET read_at = COALESCE(read_at, ?) WHERE id = ?`, at, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// MarkAllNotificationsRead marks every unread notification read.
func (t *Tx) MarkAllNotificationsRead(at string) error {
	_, err := t.exec(`UPDATE notifications SET read_at = ? WHERE read_at IS NULL`, at)
	return err
}

// PruneNotifications keeps the newest keep notifications.
func (t *Tx) PruneNotifications(keep int) error {
	_, err := t.exec(`DELETE FROM notifications WHERE id NOT IN (SELECT id FROM notifications ORDER BY id DESC LIMIT ?)`, keep)
	return err
}
