package store

import "database/sql"

const sprintColumns = `id, board_id, name, goal, starts_on, ends_on, status, started_at, closed_at`

func scanSprint(row interface{ Scan(...any) error }) (*Sprint, error) {
	var s Sprint
	var starts, ends, closed sql.NullString
	if err := row.Scan(&s.ID, &s.BoardID, &s.Name, &s.Goal, &starts, &ends, &s.Status, &s.StartedAt, &closed); err != nil {
		return nil, notFound(err)
	}
	s.StartsOn, s.EndsOn, s.ClosedAt = strPtr(starts), strPtr(ends), strPtr(closed)
	return &s, nil
}

// CreateSprint inserts an active sprint and fills its ID.
func (t *Tx) CreateSprint(s *Sprint) error {
	res, err := t.exec(`INSERT INTO sprints (board_id, name, goal, starts_on, ends_on, status, started_at) VALUES (?, ?, ?, ?, ?, 'active', ?)`,
		s.BoardID, s.Name, s.Goal, nullString(s.StartsOn), nullString(s.EndsOn), s.StartedAt)
	if err != nil {
		return err
	}
	s.Status = "active"
	s.ID, err = res.LastInsertId()
	return err
}

// ActiveSprint returns the board's active sprint, or nil when there is none.
func (t *Tx) ActiveSprint(boardID int64) (*Sprint, error) {
	s, err := scanSprint(t.queryRow(`SELECT `+sprintColumns+` FROM sprints WHERE board_id = ? AND status = 'active'`, boardID))
	if err == ErrNotFound {
		return nil, nil
	}
	return s, err
}

// SprintByID returns a sprint.
func (t *Tx) SprintByID(id int64) (*Sprint, error) {
	return scanSprint(t.queryRow(`SELECT `+sprintColumns+` FROM sprints WHERE id = ?`, id))
}

// ListSprints returns a board's sprints, oldest first.
func (t *Tx) ListSprints(boardID int64) ([]*Sprint, error) {
	rows, err := t.query(`SELECT `+sprintColumns+` FROM sprints WHERE board_id = ? ORDER BY id`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*Sprint{}
	for rows.Next() {
		s, err := scanSprint(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// UpdateSprint saves name, goal and dates.
func (t *Tx) UpdateSprint(s *Sprint) error {
	_, err := t.exec(`UPDATE sprints SET name = ?, goal = ?, starts_on = ?, ends_on = ? WHERE id = ?`,
		s.Name, s.Goal, nullString(s.StartsOn), nullString(s.EndsOn), s.ID)
	return err
}

// CloseSprint marks a sprint closed.
func (t *Tx) CloseSprint(id int64, at string) error {
	_, err := t.exec(`UPDATE sprints SET status = 'closed', closed_at = ? WHERE id = ?`, at, id)
	return err
}

// AdoptCards puts every card outside the backlog that is unfinished and in no sprint into sprintID.
func (t *Tx) AdoptCards(boardID, sprintID int64) error {
	_, err := t.exec(`UPDATE cards SET sprint_id = ? WHERE board_id = ? AND sprint_id IS NULL AND status NOT IN ('backlog', 'finished')`, sprintID, boardID)
	return err
}
