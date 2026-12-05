package models

import (
    "database/sql"
    "strings"
    "time"
)

type AuditEntry struct {
    ID       int
    At       time.Time
    UserID   int
    Username string
    Role     string
    Action   string
    Method   string
    Path     string
    Status   int
    IP       string
}

// Refused says the action was not carried out (wrong login, no permission, account locked).
func (e AuditEntry) Refused() bool { return e.Status >= 400 }

func (e AuditEntry) When() string { return e.At.Local().Format("2 Jan 2006, 15:04:05") }

func AddAudit(db *sql.DB, e AuditEntry) error {
    _, err := db.Exec(`INSERT INTO audit_log (at, user_id, username, role, action, method, path, status, ip)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
        e.At.Unix(), nullInt(e.UserID), e.Username, e.Role, e.Action, e.Method, e.Path, e.Status, e.IP)
    return err
}

// AuditFilter narrows the log. Empty fields mean "no limit".
type AuditFilter struct {
    Username string // exact (case-insensitive)
    Text     string // words inside the action
    From     string // YYYY-MM-DD
    To       string // YYYY-MM-DD, inclusive
    Refused  bool   // only refused actions
    Limit    int
    Offset   int
}

func (f AuditFilter) where() (string, []any) {
    var conds []string
    var args []any
    if f.Username != "" {
        conds = append(conds, "LOWER(username) = ?")
        args = append(args, strings.ToLower(f.Username))
    }
    if f.Text != "" {
        conds = append(conds, "LOWER(action) LIKE ? ESCAPE '\\'")
        esc := strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(strings.ToLower(f.Text))
        args = append(args, "%"+esc+"%")
    }
    if t, err := time.ParseInLocation("2006-01-02", f.From, time.Local); err == nil {
        conds = append(conds, "at >= ?")
        args = append(args, t.Unix())
    }
    if t, err := time.ParseInLocation("2006-01-02", f.To, time.Local); err == nil {
        conds = append(conds, "at < ?")
        args = append(args, t.AddDate(0, 0, 1).Unix())
    }
    if f.Refused {
        conds = append(conds, "status >= 400")
    }
    if len(conds) == 0 {
        return "", nil
    }
    return " WHERE " + strings.Join(conds, " AND "), args
}

// ListAudit returns one page of the log (newest first) and how many entries match in total.
func ListAudit(db *sql.DB, f AuditFilter) ([]AuditEntry, int, error) {
    where, args := f.where()
    var total int
    if err := db.QueryRow("SELECT COUNT(*) FROM audit_log"+where, args...).Scan(&total); err != nil {
        return nil, 0, err
    }
    limit := f.Limit
    if limit <= 0 {
        limit = 50
    }
    rows, err := db.Query(`SELECT id, at, COALESCE(user_id, 0), username, role, action, method, path, status, ip
        FROM audit_log`+where+" ORDER BY at DESC, id DESC LIMIT ? OFFSET ?", append(args, limit, f.Offset)...)
    if err != nil {
        return nil, 0, err
    }
    defer rows.Close()

    var list []AuditEntry
    for rows.Next() {
        var e AuditEntry
        var secs int64
        if err := rows.Scan(&e.ID, &secs, &e.UserID, &e.Username, &e.Role, &e.Action, &e.Method, &e.Path, &e.Status, &e.IP); err != nil {
            return nil, 0, err
        }
        e.At = time.Unix(secs, 0)
        list = append(list, e)
    }
    return list, total, rows.Err()
}

// AuditNameLookup finds the name of a record, so "Deleted student 12" can say whose.
// kind is one of student, teacher, parent, class, fee, exam, notice, event, homework, year, user.
func AuditNameLookup(db *sql.DB, kind string, id int) string {
    queries := map[string]string{
        "student": "SELECT name FROM students WHERE id = ?",
        "teacher": "SELECT name FROM teachers WHERE id = ?",
        "parent":  "SELECT name FROM parents WHERE id = ?",
        "class":   "SELECT name FROM classes WHERE id = ?",
        "fee":     "SELECT name FROM fees WHERE id = ?",
        "exam":    "SELECT name FROM exams WHERE id = ?",
        "notice":  "SELECT title FROM notices WHERE id = ?",
        "event":   "SELECT title FROM events WHERE id = ?",
        "homework": "SELECT title FROM homework WHERE id = ?",
        "year":    "SELECT name FROM academic_years WHERE id = ?",
        "user":    "SELECT username FROM users WHERE id = ?",
        "charge":  "SELECT s.name || ' - ' || f.name FROM charges c JOIN students s ON s.id = c.student_id JOIN fees f ON f.id = c.fee_id WHERE c.id = ?",
    }
    q, ok := queries[kind]
    if !ok {
        return ""
    }
    var name string
    if err := db.QueryRow(q, id).Scan(&name); err != nil {
        return ""
    }
    return name
}
