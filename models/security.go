package models

import "database/sql"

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
