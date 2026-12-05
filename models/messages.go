package models

import (
    "database/sql"
    "errors"
    "time"
)

const (
    MaxMessageSubject = 100
    MaxMessageBody    = 2000
)

// Recipient is a person someone is allowed to write to.
type Recipient struct {
    UserID int
    Name   string
    Role   string
    Detail string // for example "parent of Amy, Rahim" or "teaches Math"
}

// Message is one message as shown in a mailbox.
type Message struct {
    ID        int
    ThreadID  int
    OtherID   int    // the other person's user ID (recipient in Sent, sender in Inbox)
    OtherName string // and their name
    Subject   string
    Body      string
    CreatedAt string // shown in the server's time zone
    Read      bool
    Mine      bool // I wrote it (used when a whole conversation is shown)
    Last      bool // the newest message of a conversation
}

// FormatDBTime shows a database time ("2026-11-21 14:05:09", stored in UTC) as "21 Nov, 14:05".
func FormatDBTime(stored string) string {
    t, err := time.ParseInLocation("2006-01-02 15:04:05", stored, time.UTC)
    if err != nil {
        return stored
    }
    return t.Local().Format("2 Jan, 15:04")
}

// MessageRecipients lists who a user may write to:
//   - an admin: every teacher and parent
//   - a teacher: the school office and the parents of students in the classes they teach
//   - a parent: the school office and the teachers of their children's classes
//
// Students cannot send messages.
func MessageRecipients(db *sql.DB, role string, userID int) ([]Recipient, error) {
    var list []Recipient
    collect := func(query string, role string, args ...any) error {
        rows, err := db.Query(query, args...)
        if err != nil {
            return err
        }
        defer rows.Close()
        for rows.Next() {
            r := Recipient{Role: role}
            if err := rows.Scan(&r.UserID, &r.Name, &r.Detail); err != nil {
                return err
            }
            list = append(list, r)
        }
        return rows.Err()
    }
    office := `SELECT id, 'School office (' || username || ')', '' FROM users WHERE role = 'admin' AND id <> ? ORDER BY username`

    switch role {
    case "admin":
        if err := collect(`SELECT t.user_id, t.name, COALESCE(GROUP_CONCAT(DISTINCT b.name), '')
            FROM teachers t LEFT JOIN teacher_subjects ts ON ts.teacher_id = t.id
            LEFT JOIN subjects b ON b.id = ts.subject_id GROUP BY t.user_id, t.name ORDER BY t.name`, "teacher"); err != nil {
            return nil, err
        }
        if err := collect(`SELECT p.user_id, p.name, COALESCE('parent of ' || GROUP_CONCAT(DISTINCT s.name), '')
            FROM parents p LEFT JOIN parent_students ps ON ps.parent_id = p.id
            LEFT JOIN students s ON s.id = ps.student_id GROUP BY p.user_id, p.name ORDER BY p.name`, "parent"); err != nil {
            return nil, err
        }
    case "teacher":
        if err := collect(office, "admin", userID); err != nil {
            return nil, err
        }
        if err := collect(`SELECT p.user_id, p.name, 'parent of ' || GROUP_CONCAT(DISTINCT s.name)
            FROM teachers t
            JOIN teacher_subjects ts ON ts.teacher_id = t.id
            JOIN subjects b ON b.id = ts.subject_id
            JOIN students s ON s.class_id = b.class_id
            JOIN parent_students ps ON ps.student_id = s.id
            JOIN parents p ON p.id = ps.parent_id
            WHERE t.user_id = ? GROUP BY p.user_id, p.name ORDER BY p.name`, "parent", userID); err != nil {
            return nil, err
        }
    case "parent":
        if err := collect(office, "admin", userID); err != nil {
            return nil, err
        }
        if err := collect(`SELECT t.user_id, t.name, 'teaches ' || GROUP_CONCAT(DISTINCT b.name)
            FROM parents p
            JOIN parent_students ps ON ps.parent_id = p.id
            JOIN students s ON s.id = ps.student_id
            JOIN subjects b ON b.class_id = s.class_id
            JOIN teacher_subjects ts ON ts.subject_id = b.id
            JOIN teachers t ON t.id = ts.teacher_id
            WHERE p.user_id = ? GROUP BY t.user_id, t.name ORDER BY t.name`, "teacher", userID); err != nil {
            return nil, err
        }
    }
    return list, nil
}

// SendMessage stores a message. A new conversation passes threadID 0; a reply passes the
// conversation's thread ID.
func SendMessage(db *sql.DB, senderID, recipientID int, subject, body string, threadID int) (int, error) {
    res, err := db.Exec("INSERT INTO messages (thread_id, sender_id, recipient_id, subject, body) VALUES (?, ?, ?, ?, ?)",
        threadID, senderID, recipientID, subject, body)
    if err != nil {
        return 0, err
    }
    id64, err := res.LastInsertId()
    if err != nil {
        return 0, err
    }
    id := int(id64)
    if threadID == 0 {
        if _, err := db.Exec("UPDATE messages SET thread_id = id WHERE id = ?", id); err != nil {
            return 0, err
        }
    }
    return id, nil
}

// displayName is the name shown for a user: teacher and parent names, or the school office.
const displayName = `COALESCE(t.name, p.name, 'School office')`

// ListSent returns the messages a user has sent (and not deleted), newest first.
func ListSent(db *sql.DB, userID int) ([]Message, error) {
    rows, err := db.Query(`SELECT m.id, m.thread_id, m.recipient_id, `+displayName+`, m.subject, m.body, m.created_at, m.read_at IS NOT NULL
        FROM messages m`+sprintfJoin("m.recipient_id")+`
        WHERE m.sender_id = ? AND m.deleted_by_sender = 0 ORDER BY m.created_at DESC, m.id DESC`, userID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var list []Message
    for rows.Next() {
        var m Message
        if err := rows.Scan(&m.ID, &m.ThreadID, &m.OtherID, &m.OtherName, &m.Subject, &m.Body, &m.CreatedAt, &m.Read); err != nil {
            return nil, err
        }
        m.CreatedAt = FormatDBTime(m.CreatedAt)
        m.Mine = true
        list = append(list, m)
    }
    return list, rows.Err()
}

func sprintfJoin(col string) string {
    return " LEFT JOIN teachers t ON t.user_id = " + col + " LEFT JOIN parents p ON p.user_id = " + col + " "
}

var ErrMessageNotFound = errors.New("message not found")

// ListInbox returns the messages sent to a user (not deleted), newest first.
func ListInbox(db *sql.DB, userID int) ([]Message, error) {
    rows, err := db.Query(`SELECT m.id, m.thread_id, m.sender_id, `+displayName+`, m.subject, m.body, m.created_at, m.read_at IS NOT NULL
        FROM messages m`+sprintfJoin("m.sender_id")+`
        WHERE m.recipient_id = ? AND m.deleted_by_recipient = 0 ORDER BY m.created_at DESC, m.id DESC`, userID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var list []Message
    for rows.Next() {
        var m Message
        if err := rows.Scan(&m.ID, &m.ThreadID, &m.OtherID, &m.OtherName, &m.Subject, &m.Body, &m.CreatedAt, &m.Read); err != nil {
            return nil, err
        }
        m.CreatedAt = FormatDBTime(m.CreatedAt)
        list = append(list, m)
    }
    return list, rows.Err()
}

// UnreadCount is how many messages are waiting for a user.
func UnreadCount(db *sql.DB, userID int) (int, error) {
    var n int
    err := db.QueryRow("SELECT COUNT(*) FROM messages WHERE recipient_id = ? AND read_at IS NULL AND deleted_by_recipient = 0",
        userID).Scan(&n)
    return n, err
}

// GetMessageFor returns one message if the user wrote it or received it (and has not deleted it).
func GetMessageFor(db *sql.DB, id, userID int) (*Message, error) {
    var m Message
    var senderID, recipientID, delS, delR int
    var senderName, recipientName string
    err := db.QueryRow(`SELECT m.id, m.thread_id, m.sender_id, m.recipient_id, m.subject, m.body, m.created_at,
            m.read_at IS NOT NULL, m.deleted_by_sender, m.deleted_by_recipient,
            COALESCE(ts.name, ps.name, 'School office'), COALESCE(tr.name, pr.name, 'School office')
        FROM messages m
        LEFT JOIN teachers ts ON ts.user_id = m.sender_id LEFT JOIN parents ps ON ps.user_id = m.sender_id
        LEFT JOIN teachers tr ON tr.user_id = m.recipient_id LEFT JOIN parents pr ON pr.user_id = m.recipient_id
        WHERE m.id = ?`, id).Scan(&m.ID, &m.ThreadID, &senderID, &recipientID, &m.Subject, &m.Body, &m.CreatedAt,
        &m.Read, &delS, &delR, &senderName, &recipientName)
    if errors.Is(err, sql.ErrNoRows) {
        return nil, ErrMessageNotFound
    }
    if err != nil {
        return nil, err
    }
    switch {
    case senderID == userID && delS == 0:
        m.Mine, m.OtherID, m.OtherName = true, recipientID, recipientName
    case recipientID == userID && delR == 0:
        m.OtherID, m.OtherName = senderID, senderName
    default:
        return nil, ErrMessageNotFound
    }
    m.CreatedAt = FormatDBTime(m.CreatedAt)
    return &m, nil
}

// MarkMessageRead marks a message as read, but only for its recipient.
func MarkMessageRead(db *sql.DB, id, userID int) error {
    _, err := db.Exec("UPDATE messages SET read_at = datetime('now') WHERE id = ? AND recipient_id = ? AND read_at IS NULL", id, userID)
    return err
}

// GetThread returns the whole conversation a message belongs to, oldest first, limited to what
// the user may see (messages they wrote or received and have not deleted).
func GetThread(db *sql.DB, threadID, userID int) ([]Message, error) {
    rows, err := db.Query(`SELECT m.id, m.thread_id, m.sender_id, m.recipient_id, m.subject, m.body, m.created_at, m.read_at IS NOT NULL,
            COALESCE(ts.name, ps.name, 'School office')
        FROM messages m
        LEFT JOIN teachers ts ON ts.user_id = m.sender_id LEFT JOIN parents ps ON ps.user_id = m.sender_id
        WHERE m.thread_id = ? AND ((m.sender_id = ? AND m.deleted_by_sender = 0) OR (m.recipient_id = ? AND m.deleted_by_recipient = 0))
        ORDER BY m.created_at, m.id`, threadID, userID, userID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var list []Message
    for rows.Next() {
        var m Message
        var sender, recipient int
        var senderName string
        if err := rows.Scan(&m.ID, &m.ThreadID, &sender, &recipient, &m.Subject, &m.Body, &m.CreatedAt, &m.Read, &senderName); err != nil {
            return nil, err
        }
        m.CreatedAt = FormatDBTime(m.CreatedAt)
        m.Mine = sender == userID
        m.OtherName = senderName // for a thread, the name of whoever wrote it
        if m.Mine {
            m.OtherID = recipient
        } else {
            m.OtherID = sender
        }
        list = append(list, m)
    }
    return list, rows.Err()
}

// MarkThreadRead marks everything sent to the user in a conversation as read.
func MarkThreadRead(db *sql.DB, threadID, userID int) error {
    _, err := db.Exec("UPDATE messages SET read_at = datetime('now') WHERE thread_id = ? AND recipient_id = ? AND read_at IS NULL", threadID, userID)
    return err
}

// DeleteThreadFor removes a conversation from one user's mailbox. The other person keeps their copy.
func DeleteThreadFor(db *sql.DB, threadID, userID int) error {
    tx, err := db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()
    if _, err := tx.Exec("UPDATE messages SET deleted_by_sender = 1 WHERE thread_id = ? AND sender_id = ?", threadID, userID); err != nil {
        return err
    }
    if _, err := tx.Exec("UPDATE messages SET deleted_by_recipient = 1 WHERE thread_id = ? AND recipient_id = ?", threadID, userID); err != nil {
        return err
    }
    return tx.Commit()
}
