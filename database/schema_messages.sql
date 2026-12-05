CREATE TABLE IF NOT EXISTS messages (
    id                   INTEGER PRIMARY KEY AUTOINCREMENT,
    thread_id            INTEGER NOT NULL DEFAULT 0,   -- the id of the first message of the conversation
    sender_id            INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    recipient_id         INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    subject              TEXT NOT NULL,
    body                 TEXT NOT NULL,
    created_at           TEXT NOT NULL DEFAULT (datetime('now')),
    read_at              TEXT,                          -- NULL = not read yet
    deleted_by_sender    INTEGER NOT NULL DEFAULT 0,
    deleted_by_recipient INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_messages_recipient ON messages(recipient_id, created_at);
CREATE INDEX IF NOT EXISTS idx_messages_sender ON messages(sender_id, created_at);
CREATE INDEX IF NOT EXISTS idx_messages_thread ON messages(thread_id);
