-- Who submitted a card for review, or took it back: the agent or the user.
ALTER TABLE reviews ADD COLUMN author TEXT NOT NULL DEFAULT 'agent' CHECK (author IN ('user', 'agent'));
