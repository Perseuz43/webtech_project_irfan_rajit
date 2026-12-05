CREATE TABLE IF NOT EXISTS fee_reminders (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    student_id INTEGER NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    sent_by    INTEGER REFERENCES users(id) ON DELETE SET NULL,
    at         INTEGER NOT NULL,            -- Unix time in seconds
    amount     INTEGER NOT NULL DEFAULT 0   -- what the family owed when they were reminded
);

CREATE INDEX IF NOT EXISTS idx_fee_reminders_student ON fee_reminders(student_id, at);
