package models

import "database/sql"

type UserRow struct {
    ID       int
    Username string
    Role     string
    Name     string

    MustChange bool // has to choose a new password at the next login

    FailedLogins int  // wrong passwords in the last 15 minutes (filled in by the page)
    Locked       bool // too many of them: the account is locked right now

    LastLogin string // stored time of the last successful login, "" = never
}

func GetUserByID(db *sql.DB, id int) (*User, error) {
    u := &User{}
    err := db.QueryRow("SELECT id, username, password_hash, role FROM users WHERE id = ?", id).
        Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role)
    if err != nil {
        return nil, notFoundIf(err)
    }
    return u, nil
}

// SetPassword hashes the new password with bcrypt and saves it.
func SetPassword(db *sql.DB, userID int, password string) error {
    hash, err := hashPassword(password)
    if err != nil {
        return err
    }
    res, err := db.Exec("UPDATE users SET password_hash = ? WHERE id = ?", hash, userID)
    if err != nil {
        return err
    }
    n, err := res.RowsAffected()
    if err != nil {
        return err
    }
    if n == 0 {
        return ErrNotFound
    }
    return nil
}

// ListUsers lists every account with the name from its student, teacher or parent profile.
func ListUsers(db *sql.DB) ([]UserRow, error) {
    rows, err := db.Query(`SELECT u.id, u.username, u.role, COALESCE(s.name, t.name, p.name, ''),
            COALESCE(sec.must_change, 0), COALESCE(sec.last_login, '')
        FROM users u
        LEFT JOIN user_security sec ON sec.user_id = u.id
        LEFT JOIN students s ON s.user_id = u.id
        LEFT JOIN teachers t ON t.user_id = u.id
        LEFT JOIN parents p ON p.user_id = u.id
        ORDER BY CASE u.role WHEN 'admin' THEN 0 WHEN 'teacher' THEN 1 WHEN 'parent' THEN 2 ELSE 3 END,
            u.username`)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var list []UserRow
    for rows.Next() {
        var u UserRow
        var must int
        if err := rows.Scan(&u.ID, &u.Username, &u.Role, &u.Name, &must, &u.LastLogin); err != nil {
            return nil, err
        }
        u.MustChange = must == 1
        list = append(list, u)
    }
    return list, rows.Err()
}
