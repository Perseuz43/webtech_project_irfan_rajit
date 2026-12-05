package models

import (
    "database/sql"
    "strings"
    "time"
)

const (
    MaxFailedLogins = 5                // wrong passwords allowed in the window
    LockWindow      = 15 * time.Minute // how far back failed logins are counted
)

// loginKey makes "Rahim " and "rahim" count as the same account.
func loginKey(username string) string { return strings.ToLower(strings.TrimSpace(username)) }

// RecordFailedLogin remembers one wrong-password (or unknown-username) attempt.
func RecordFailedLogin(db *sql.DB, username, ip string, at time.Time) error {
    _, err := db.Exec("INSERT INTO login_attempts (username, ip, at) VALUES (?, ?, ?)",
        loginKey(username), ip, at.Unix())
    return err
}

// ClearFailedLogins forgets the failed attempts of an account (after a good login or an
// administrator's unlock).
func ClearFailedLogins(db *sql.DB, username string) error {
    _, err := db.Exec("DELETE FROM login_attempts WHERE username = ?", loginKey(username))
    return err
}

// RecentFailedLogins returns when the account's failed attempts happened inside the window,
// newest first.
func RecentFailedLogins(db *sql.DB, username string, now time.Time) ([]time.Time, error) {
    rows, err := db.Query("SELECT at FROM login_attempts WHERE username = ? AND at > ? ORDER BY at DESC",
        loginKey(username), now.Add(-LockWindow).Unix())
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var list []time.Time
    for rows.Next() {
        var secs int64
        if err := rows.Scan(&secs); err != nil {
            return nil, err
        }
        list = append(list, time.Unix(secs, 0))
    }
    return list, rows.Err()
}

// FailedLoginCounts returns, for every account name with recent failures, how many there are.
func FailedLoginCounts(db *sql.DB, now time.Time) (map[string]int, error) {
    rows, err := db.Query("SELECT username, COUNT(*) FROM login_attempts WHERE at > ? GROUP BY username",
        now.Add(-LockWindow).Unix())
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    m := make(map[string]int)
    for rows.Next() {
        var name string
        var n int
        if err := rows.Scan(&name, &n); err != nil {
            return nil, err
        }
        m[name] = n
    }
    return m, rows.Err()
}

// ForgetOldLoginAttempts keeps the table small by removing attempts older than a day.
func ForgetOldLoginAttempts(db *sql.DB, now time.Time) error {
    _, err := db.Exec("DELETE FROM login_attempts WHERE at < ?", now.Add(-24*time.Hour).Unix())
    return err
}

// LoginKey is the name under which an account's attempts are stored.
func LoginKey(username string) string { return loginKey(username) }
