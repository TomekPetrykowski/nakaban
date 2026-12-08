package store

import (
	"strings"
)

func (t *Tx) attachChecklists(cards []*Card) error {
	if len(cards) == 0 {
		return nil
	}
	byID := make(map[int64]*Card, len(cards))
	args := make([]any, 0, len(cards))
	for _, c := range cards {
		byID[c.ID] = c
		args = append(args, c.ID)
	}
	rows, err := t.query(`SELECT id, card_id, text, done, position, updated_by, updated_at FROM checklist
		WHERE card_id IN (?`+strings.Repeat(",?", len(args)-1)+`) ORDER BY card_id, position`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var i ChecklistItem
		if err := rows.Scan(&i.ID, &i.CardID, &i.Text, &i.Done, &i.Position, &i.UpdatedBy, &i.UpdatedAt); err != nil {
			return err
		}
		byID[i.CardID].Checklist = append(byID[i.CardID].Checklist, i)
	}
	return rows.Err()
}

// LoadChecklist fills c.Checklist.
func (t *Tx) LoadChecklist(c *Card) error {
	c.Checklist = []ChecklistItem{}
	return t.attachChecklists([]*Card{c})
}

// LoadDetails fills c.Checklist and c.Files.
func (t *Tx) LoadDetails(c *Card) error {
	c.Checklist, c.Files, c.Timeline = []ChecklistItem{}, []Attachment{}, []*TimelineEntry{}
	return t.loadDetails([]*Card{c})
}

// AddChecklistItem appends an item to the end of a card's checklist.
func (t *Tx) AddChecklistItem(i *ChecklistItem) error {
	err := t.queryRow(`SELECT COALESCE(MAX(position), 0) + 1 FROM checklist WHERE card_id = ?`, i.CardID).Scan(&i.Position)
	if err != nil {
		return err
	}
	res, err := t.exec(`INSERT INTO checklist (card_id, text, done, position, updated_by, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		i.CardID, i.Text, i.Done, i.Position, i.UpdatedBy, i.UpdatedAt)
	if err != nil {
		return err
	}
	i.ID, err = res.LastInsertId()
	return err
}

// ChecklistItemByID returns one item.
func (t *Tx) ChecklistItemByID(id int64) (*ChecklistItem, error) {
	var i ChecklistItem
	err := t.queryRow(`SELECT id, card_id, text, done, position, updated_by, updated_at FROM checklist WHERE id = ?`, id).
		Scan(&i.ID, &i.CardID, &i.Text, &i.Done, &i.Position, &i.UpdatedBy, &i.UpdatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	return &i, nil
}

// SaveChecklistItem writes text, done and position.
func (t *Tx) SaveChecklistItem(i *ChecklistItem) error {
	_, err := t.exec(`UPDATE checklist SET text = ?, done = ?, position = ?, updated_by = ?, updated_at = ? WHERE id = ?`,
		i.Text, i.Done, i.Position, i.UpdatedBy, i.UpdatedAt, i.ID)
	return err
}

// DeleteChecklistItem removes one item.
func (t *Tx) DeleteChecklistItem(id int64) error {
	_, err := t.exec(`DELETE FROM checklist WHERE id = ?`, id)
	return err
}
