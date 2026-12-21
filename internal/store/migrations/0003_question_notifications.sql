-- Questions (threads outside the review) notify the user too: allow the new kind.
CREATE TABLE notifications_new (
    id         INTEGER PRIMARY KEY,
    board_id   INTEGER NOT NULL REFERENCES boards(id) ON DELETE CASCADE,
    card_id    INTEGER REFERENCES cards(id) ON DELETE CASCADE,
    kind       TEXT NOT NULL CHECK (kind IN ('attention', 'review', 'reply', 'taken-back', 'created', 'question')),
    text       TEXT NOT NULL,
    created_at TEXT NOT NULL,
    read_at    TEXT
);
INSERT INTO notifications_new SELECT id, board_id, card_id, kind, text, created_at, read_at FROM notifications;
DROP TABLE notifications;
ALTER TABLE notifications_new RENAME TO notifications;
CREATE INDEX notifications_unread ON notifications(read_at, id);
