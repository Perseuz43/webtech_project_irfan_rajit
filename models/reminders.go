package models

import (
    "database/sql"
    "fmt"
    "sort"
    "strings"
    "time"
)

// ReminderItem is one overdue bill inside a reminder.
type ReminderItem struct {
    FeeName  string
    DueDate  string
    Due      Money
    DaysLate int
}

// Reminder collects everything one student's family owes past the due date.
type Reminder struct {
    StudentID  int
    Student    string
    Roll       int
    Class      string
    Guardian   string
    Phone      string
    Items      []ReminderItem
    Total      Money
    OldestDays int
    Message    string // the text to send (filled in by ReminderMessage)
}

// ListReminders returns the students who have overdue, unpaid fees (the longest overdue first).
// classID 0 means every class.
func ListReminders(db *sql.DB, classID int, today time.Time) ([]Reminder, error) {
    dues, err := ListDues(db, classID)
    if err != nil {
        return nil, err
    }
    byStudent := make(map[int]*Reminder)
    var order []int
    for _, c := range dues {
        if !c.Overdue {
            continue
        }
        rm, ok := byStudent[c.StudentID]
        if !ok {
            rm = &Reminder{StudentID: c.StudentID, Student: c.StudentName, Roll: c.Roll, Class: c.ClassName}
            byStudent[c.StudentID] = rm
            order = append(order, c.StudentID)
        }
        days := 0
        if d, err := time.ParseInLocation("2006-01-02", c.DueDate, today.Location()); err == nil {
            days = int(today.Sub(d).Hours() / 24)
        }
        rm.Items = append(rm.Items, ReminderItem{FeeName: c.FeeName, DueDate: c.DueDate, Due: c.Due, DaysLate: days})
        rm.Total += c.Due
        if days > rm.OldestDays {
            rm.OldestDays = days
        }
    }
    if len(order) == 0 {
        return nil, nil
    }

    // the guardian's name and phone are stored with each student
    rows, err := db.Query("SELECT id, guardian_name, phone FROM students")
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    for rows.Next() {
        var id int
        var guardian, phone string
        if err := rows.Scan(&id, &guardian, &phone); err != nil {
            return nil, err
        }
        if rm, ok := byStudent[id]; ok {
            rm.Guardian, rm.Phone = guardian, strings.Join(strings.Fields(phone), "")
        }
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }

    list := make([]Reminder, 0, len(order))
    for _, id := range order {
        list = append(list, *byStudent[id])
    }
    sort.SliceStable(list, func(i, j int) bool {
        if list[i].OldestDays != list[j].OldestDays {
            return list[i].OldestDays > list[j].OldestDays
        }
        return list[i].Student < list[j].Student
    })
    return list, nil
}

// ReminderMessage writes the text of a reminder, ready to send as an SMS or to copy.
func ReminderMessage(school string, r Reminder) string {
    var b strings.Builder
    who := "Parent/Guardian"
    if strings.TrimSpace(r.Guardian) != "" {
        who = strings.TrimSpace(r.Guardian)
    }
    fmt.Fprintf(&b, "Dear %s, this is a reminder from %s. ", who, school)
    fmt.Fprintf(&b, "%s (%s, roll %d) has unpaid fees: ", r.Student, r.Class, r.Roll)
    for i, it := range r.Items {
        if i > 0 {
            b.WriteString("; ")
        }
        fmt.Fprintf(&b, "%s %s (due %s)", it.FeeName, it.Due, it.DueDate)
    }
    fmt.Fprintf(&b, ". Total due: %s. Please pay at the school office. If you have already paid, please ignore this message. Thank you.", r.Total)
    return b.String()
}

// ReminderLog is one entry of the reminder history.
type ReminderLog struct {
    ID      int
    Student string
    Class   string
    Amount  Money
    By      string
    At      time.Time
}

func (l ReminderLog) When() string { return l.At.Local().Format("2 Jan 2006, 15:04") }

// RecordReminder notes that someone reminded a student's family about their fees.
func RecordReminder(db *sql.DB, studentID, userID int, amount Money, at time.Time) error {
    _, err := db.Exec("INSERT INTO fee_reminders (student_id, sent_by, at, amount) VALUES (?, ?, ?, ?)",
        studentID, nullInt(userID), at.Unix(), int64(amount))
    return err
}

// LastReminderTimes returns, for each student, when they were last reminded.
func LastReminderTimes(db *sql.DB) (map[int]time.Time, error) {
    rows, err := db.Query("SELECT student_id, MAX(at) FROM fee_reminders GROUP BY student_id")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    m := make(map[int]time.Time)
    for rows.Next() {
        var id int
        var secs int64
        if err := rows.Scan(&id, &secs); err != nil {
            return nil, err
        }
        m[id] = time.Unix(secs, 0)
    }
    return m, rows.Err()
}

// ListReminderLog returns the newest reminders first.
func ListReminderLog(db *sql.DB, limit int) ([]ReminderLog, error) {
    rows, err := db.Query(`SELECT r.id, s.name, COALESCE(c.name, ''), r.amount, COALESCE(u.username, ''), r.at
        FROM fee_reminders r
        JOIN students s ON s.id = r.student_id
        LEFT JOIN classes c ON c.id = s.class_id
        LEFT JOIN users u ON u.id = r.sent_by
        ORDER BY r.at DESC, r.id DESC LIMIT ?`, limit)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var list []ReminderLog
    for rows.Next() {
        var l ReminderLog
        var amount, secs int64
        if err := rows.Scan(&l.ID, &l.Student, &l.Class, &amount, &l.By, &secs); err != nil {
            return nil, err
        }
        l.Amount, l.At = Money(amount), time.Unix(secs, 0)
        list = append(list, l)
    }
    return list, rows.Err()
}

// DaysAgoText turns a time into "today", "yesterday" or "5 days ago".
func DaysAgoText(t, now time.Time) string {
    days := int(now.Sub(t).Hours() / 24)
    switch {
    case days <= 0 && now.Day() == t.Day():
        return "today"
    case days <= 1:
        return "yesterday"
    }
    return fmt.Sprintf("%d days ago", days)
}
