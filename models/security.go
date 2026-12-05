package models

import (
    "database/sql"
    "time"
)

// SetMustChange marks an account that has to choose a new password at its next login
// (or removes the mark).
func SetMustChange(db *sql.DB, userID int, must bool) error {
    value := 0
    if must {
        value = 1
    }
    _, err := db.Exec(`INSERT INTO user_security (user_id, must_change) VALUES (?, ?)
        ON CONFLICT(user_id) DO UPDATE SET must_change = excluded.must_change`, userID, value)
    return err
}

// MustChange says whether the account has to change its password.
func MustChange(db *sql.DB, userID int) (bool, error) {
    var n int
    err := db.QueryRow("SELECT must_change FROM user_security WHERE user_id = ?", userID).Scan(&n)
    if err == sql.ErrNoRows {
        return false, nil
    }
    return n == 1, err
}

// loginTimeLayout is how a stored login time is kept: UTC, so it never depends on a time zone.
const loginTimeLayout = time.RFC3339

// RecordLogin saves the time of a successful login and returns the time of the previous one
// ("" when this is the first login).
func RecordLogin(db *sql.DB, userID int, now time.Time) (previous string, err error) {
    tx, err := db.Begin()
    if err != nil {
        return "", err
    }
    defer tx.Rollback()

    err = tx.QueryRow("SELECT last_login FROM user_security WHERE user_id = ?", userID).Scan(&previous)
    if err != nil && err != sql.ErrNoRows {
        return "", err
    }
    if _, err := tx.Exec(`INSERT INTO user_security (user_id, last_login) VALUES (?, ?)
        ON CONFLICT(user_id) DO UPDATE SET last_login = excluded.last_login`,
        userID, now.UTC().Format(loginTimeLayout)); err != nil {
        return "", err
    }
    return previous, tx.Commit()
}

// FormatLoginTime shows a stored login time in the server's time zone, for example
// "21 Nov 2026, 14:05". An empty or damaged value gives "".
func FormatLoginTime(stored string) string {
    t, err := time.Parse(loginTimeLayout, stored)
    if err != nil {
        return ""
    }
    return t.Local().Format("2 Jan 2006, 15:04")
}
