CREATE TABLE IF NOT EXISTS audit_log (
    id       INTEGER PRIMARY KEY AUTOINCREMENT,
    at       INTEGER NOT NULL,              -- Unix time in seconds
    user_id  INTEGER,                       -- NULL for a failed login
    username TEXT NOT NULL DEFAULT '',
    role     TEXT NOT NULL DEFAULT '',
    action   TEXT NOT NULL,                 -- a readable sentence, for example "Deleted student Rahim Uddin"
    method   TEXT NOT NULL,
    path     TEXT NOT NULL,
    status   INTEGER NOT NULL,              -- the HTTP answer: 2xx/3xx worked, 401/403/429 were refused
    ip       TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_audit_at ON audit_log(at);
CREATE INDEX IF NOT EXISTS idx_audit_user ON audit_log(username, at);
