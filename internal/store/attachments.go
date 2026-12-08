package store

import "strings"

// Attachment is an image stored on disk under its SHA-256. Markdown links it as /files/<id>.
type Attachment struct {
	ID        int64  `json:"id"`
	CardID    int64  `json:"-"`
	Name      string `json:"name"`
	Mime      string `json:"mime"`
	Size      int64  `json:"size"`
	SHA256    string `json:"-"`
	Width     int    `json:"w"`
	Height    int    `json:"h"`
	CreatedBy string `json:"createdBy"`
	CreatedAt string `json:"createdAt"`
}

const attachmentColumns = `id, card_id, filename, mime, size, sha256, width, height, created_by, created_at`

func scanAttachment(row interface{ Scan(...any) error }) (*Attachment, error) {
	var a Attachment
	if err := row.Scan(&a.ID, &a.CardID, &a.Name, &a.Mime, &a.Size, &a.SHA256, &a.Width, &a.Height, &a.CreatedBy, &a.CreatedAt); err != nil {
		return nil, notFound(err)
	}
	return &a, nil
}

// InsertAttachment stores a and fills its ID.
func (t *Tx) InsertAttachment(a *Attachment) error {
	res, err := t.exec(`INSERT INTO attachments (card_id, filename, mime, size, sha256, width, height, created_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.CardID, a.Name, a.Mime, a.Size, a.SHA256, a.Width, a.Height, a.CreatedBy, a.CreatedAt)
	if err != nil {
		return err
	}
	a.ID, err = res.LastInsertId()
	return err
}

// AttachmentByID returns one attachment.
func (t *Tx) AttachmentByID(id int64) (*Attachment, error) {
	return scanAttachment(t.queryRow(`SELECT `+attachmentColumns+` FROM attachments WHERE id = ?`, id))
}

func (t *Tx) attachFiles(cards []*Card) error {
	if len(cards) == 0 {
		return nil
	}
	byID := make(map[int64]*Card, len(cards))
	args := make([]any, 0, len(cards))
	for _, c := range cards {
		byID[c.ID] = c
		args = append(args, c.ID)
	}
	rows, err := t.query(`SELECT `+attachmentColumns+` FROM attachments
		WHERE card_id IN (?`+strings.Repeat(",?", len(args)-1)+`) ORDER BY card_id, id`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		a, err := scanAttachment(rows)
		if err != nil {
			return err
		}
		byID[a.CardID].Files = append(byID[a.CardID].Files, *a)
	}
	return rows.Err()
}
