CREATE TABLE IF NOT EXISTS login_attempts (
    id       INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL,      -- lower case, exactly as typed (it may not even exist)
    ip       TEXT NOT NULL DEFAULT '',
    at       INTEGER NOT NULL    -- Unix time in seconds
);

CREATE INDEX IF NOT EXISTS idx_login_attempts_user ON login_attempts(username, at);
