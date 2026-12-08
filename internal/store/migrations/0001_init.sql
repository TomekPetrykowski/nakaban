-- Initial schema. See docs/PLAN.md §2.

CREATE TABLE boards (
    id          INTEGER PRIMARY KEY,
    slug        TEXT NOT NULL UNIQUE,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    key         TEXT NOT NULL UNIQUE,
    next_number INTEGER NOT NULL DEFAULT 1,
    created_at  TEXT NOT NULL,
    archived_at TEXT
);

CREATE TABLE sprints (
    id         INTEGER PRIMARY KEY,
    board_id   INTEGER NOT NULL REFERENCES boards(id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    goal       TEXT NOT NULL DEFAULT '',
    starts_on  TEXT,
    ends_on    TEXT,
    status     TEXT NOT NULL CHECK (status IN ('active', 'closed')),
    started_at TEXT NOT NULL,
    closed_at  TEXT
);

-- At most one active sprint per board.
CREATE UNIQUE INDEX sprints_one_active ON sprints(board_id) WHERE status = 'active';

CREATE TABLE cards (
    id                INTEGER PRIMARY KEY,
    board_id          INTEGER NOT NULL REFERENCES boards(id) ON DELETE CASCADE,
    sprint_id         INTEGER REFERENCES sprints(id) ON DELETE SET NULL,
    number            INTEGER NOT NULL,
    title             TEXT NOT NULL,
    description_md    TEXT NOT NULL DEFAULT '',
    status            TEXT NOT NULL CHECK (status IN ('backlog', 'todo', 'in-progress', 'accepting', 'finished')),
    position          REAL NOT NULL,
    created_by        TEXT NOT NULL CHECK (created_by IN ('user', 'agent')),
    review_state      TEXT NOT NULL DEFAULT 'none' CHECK (review_state IN ('none', 'pending', 'changes_requested', 'accepted')),
    review_round      INTEGER NOT NULL DEFAULT 0,
    attention_message TEXT,
    attention_since   TEXT,
    created_at        TEXT NOT NULL,
    updated_at        TEXT NOT NULL,
    started_at        TEXT,
    submitted_at      TEXT,
    finished_at       TEXT,
    UNIQUE (board_id, number)
);

CREATE INDEX cards_board_status ON cards(board_id, status, position);
CREATE INDEX cards_sprint ON cards(sprint_id);

CREATE TABLE checklist (
    id         INTEGER PRIMARY KEY,
    card_id    INTEGER NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    text       TEXT NOT NULL,
    done       INTEGER NOT NULL DEFAULT 0,
    position   REAL NOT NULL,
    updated_by TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX checklist_card ON checklist(card_id, position);

CREATE TABLE reviews (
    id         INTEGER PRIMARY KEY,
    card_id    INTEGER NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    kind       TEXT NOT NULL CHECK (kind IN ('submission', 'review', 'taken-back')),
    verdict    TEXT CHECK (verdict IN ('comment', 'request_changes', 'accept')),
    body_md    TEXT NOT NULL DEFAULT '',
    round      INTEGER NOT NULL,
    created_at TEXT NOT NULL
);

CREATE INDEX reviews_card ON reviews(card_id, id);

CREATE TABLE comments (
    id          INTEGER PRIMARY KEY,
    card_id     INTEGER NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    review_id   INTEGER REFERENCES reviews(id) ON DELETE CASCADE,
    thread_id   INTEGER,
    author      TEXT NOT NULL CHECK (author IN ('user', 'agent')),
    body_md     TEXT NOT NULL,
    resolved_at TEXT,
    created_at  TEXT NOT NULL
);

CREATE INDEX comments_card ON comments(card_id, id);

CREATE TABLE attachments (
    id         INTEGER PRIMARY KEY,
    card_id    INTEGER NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    filename   TEXT NOT NULL,
    mime       TEXT NOT NULL,
    size       INTEGER NOT NULL,
    sha256     TEXT NOT NULL,
    width      INTEGER NOT NULL DEFAULT 0,
    height     INTEGER NOT NULL DEFAULT 0,
    caption    TEXT NOT NULL DEFAULT '',
    created_by TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE INDEX attachments_card ON attachments(card_id);

CREATE TABLE events (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    board_id     INTEGER,
    card_id      INTEGER,
    type         TEXT NOT NULL,
    actor        TEXT NOT NULL,
    payload_json TEXT NOT NULL,
    created_at   TEXT NOT NULL
);

CREATE INDEX events_board ON events(board_id, id);

CREATE TABLE notifications (
    id         INTEGER PRIMARY KEY,
    board_id   INTEGER NOT NULL REFERENCES boards(id) ON DELETE CASCADE,
    card_id    INTEGER REFERENCES cards(id) ON DELETE CASCADE,
    kind       TEXT NOT NULL CHECK (kind IN ('attention', 'review', 'reply', 'taken-back', 'created')),
    text       TEXT NOT NULL,
    created_at TEXT NOT NULL,
    read_at    TEXT
);

CREATE INDEX notifications_unread ON notifications(read_at, id);
