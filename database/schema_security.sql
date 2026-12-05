CREATE TABLE IF NOT EXISTS user_security (
    user_id     INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    must_change INTEGER NOT NULL DEFAULT 0 CHECK (must_change IN (0, 1)),
    last_login  TEXT NOT NULL DEFAULT ''
);
