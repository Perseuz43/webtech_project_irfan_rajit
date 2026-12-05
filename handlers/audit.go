package handlers

import (
    "log"
    "net/http"
    "regexp"
    "strconv"
    "strings"
    "time"

    "github.com/Perseuz43/webtech_project_irfan_rajit/models"
)

// An audit rule turns a request into a readable sentence. {name} is the name of the record in
// the address (looked up BEFORE the action, so a deleted record can still be named) and
// {form:title} is a value from the submitted form. Passwords and message texts are never recorded.
type auditRule struct {
    re   *regexp.Regexp
    kind string // what group 1 of the address is, for {name}
    text string
}

func rule(pattern, kind, text string) auditRule {
    return auditRule{re: regexp.MustCompile("^" + pattern + "$"), kind: kind, text: text}
}

var auditRules = []auditRule{
    rule(`/account/password`, "", "Changed their own password"),
    rule(`/admin/users/(\d+)/password`, "user", "Reset the password of {name}"),
    rule(`/admin/users/(\d+)/unlock`, "user", "Unlocked the account {name}"),
    rule(`/admin/settings`, "", "Changed the school settings"),
    rule(`/admin/settings/logo`, "", "Uploaded a school logo"),
    rule(`/admin/settings/logo/delete`, "", "Removed the school logo"),
    rule(`/admin/demo`, "", "Loaded the demo school"),
    rule(`/admin/backup/download`, "", "Downloaded a backup of the database"),
    rule(`/admin/backup/now`, "", "Made a backup in the backups folder"),
    rule(`/pay/(\d+)`, "charge", "Paid online for {name}"),
    rule(`/admin/reminders/(\d+)/sent`, "student", "Marked the family of {name} as reminded about fees"),

    rule(`/admin/students`, "", "Added student {form:name}"),
    rule(`/admin/students/import`, "", "Imported students from a CSV file"),
    rule(`/admin/students/(\d+)`, "student", "Edited student {name}"),
    rule(`/admin/students/(\d+)/delete`, "student", "Deleted student {name}"),
    rule(`/admin/students/(\d+)/photo`, "student", "Changed the photo of {name}"),
    rule(`/admin/students/(\d+)/photo/delete`, "student", "Removed the photo of {name}"),
    rule(`/admin/students/(\d+)/dob`, "student", "Set the date of birth of {name}"),
    rule(`/admin/teachers`, "", "Added teacher {form:name}"),
    rule(`/admin/teachers/(\d+)`, "teacher", "Edited teacher {name}"),
    rule(`/admin/teachers/(\d+)/subjects`, "teacher", "Changed the subjects of teacher {name}"),
    rule(`/admin/teachers/(\d+)/delete`, "teacher", "Deleted teacher {name}"),
    rule(`/admin/parents`, "", "Added parent {form:name}"),
    rule(`/admin/parents/(\d+)`, "parent", "Edited parent {name}"),
    rule(`/admin/parents/(\d+)/children`, "parent", "Changed the children of parent {name}"),
    rule(`/admin/parents/(\d+)/delete`, "parent", "Deleted parent {name}"),

    rule(`/admin/classes`, "", "Added class {form:name}"),
    rule(`/admin/classes/(\d+)/rename`, "class", "Renamed class {name}"),
    rule(`/admin/classes/(\d+)/delete`, "class", "Deleted class {name}"),
    rule(`/admin/classes/(\d+)/sections`, "class", "Added a section to class {name}"),
    rule(`/admin/classes/(\d+)/sections/\d+/delete`, "class", "Deleted a section of class {name}"),
    rule(`/admin/classes/(\d+)/subjects`, "class", "Added a subject to class {name}"),
    rule(`/admin/classes/(\d+)/subjects/\d+/delete`, "class", "Deleted a subject of class {name}"),

    rule(`/attendance`, "", "Saved attendance"),
    rule(`/marks`, "", "Saved exam marks"),
    rule(`/remarks`, "", "Saved report card remarks"),
    rule(`/admin/grading`, "", "Added a grading system"),
    rule(`/admin/grading/active`, "", "Changed the active grading system"),
    rule(`/admin/grading/\d+`, "", "Edited a grading system"),
    rule(`/admin/grading/\d+/delete`, "", "Deleted a grading system"),
    rule(`/admin/exams`, "", "Created exam {form:name}"),
    rule(`/admin/exams/(\d+)/subjects`, "exam", "Set the full marks of exam {name}"),
    rule(`/admin/exams/(\d+)/publish`, "exam", "Published or hid the results of exam {name}"),
    rule(`/admin/exams/(\d+)/delete`, "exam", "Deleted exam {name}"),

    rule(`/admin/fees`, "", "Created fee {form:name}"),
    rule(`/admin/fees/(\d+)/sync`, "fee", "Billed new students for fee {name}"),
    rule(`/admin/fees/(\d+)/delete`, "fee", "Deleted fee {name}"),
    rule(`/admin/charges/(\d+)/payments`, "charge", "Recorded a payment for {name}"),
    rule(`/admin/charges/(\d+)/payments/\d+/delete`, "charge", "Deleted a payment of {name}"),

    rule(`/admin/notices`, "", "Posted notice {form:title}"),
    rule(`/admin/notices/(\d+)`, "notice", "Edited notice {name}"),
    rule(`/admin/notices/(\d+)/delete`, "notice", "Deleted notice {name}"),
    rule(`/homework`, "", "Posted homework {form:title}"),
    rule(`/homework/(\d+)`, "homework", "Edited homework {name}"),
    rule(`/homework/(\d+)/delete`, "homework", "Deleted homework {name}"),
    rule(`/admin/events`, "", "Added calendar event {form:title}"),
    rule(`/admin/events/(\d+)`, "event", "Edited calendar event {name}"),
    rule(`/admin/events/(\d+)/delete`, "event", "Deleted calendar event {name}"),
    rule(`/admin/timetable`, "", "Saved a class timetable"),
    rule(`/admin/timetable/periods`, "", "Saved the period times"),
    rule(`/admin/years`, "", "Added academic year {form:name}"),
    rule(`/admin/years/(\d+)/current`, "year", "Made academic year {name} the current one"),
    rule(`/admin/years/(\d+)/delete`, "year", "Deleted academic year {name}"),
}

// not recorded: message texts are private, and the theme / year switches are only preferences
var auditSkip = regexp.MustCompile(`^/(messages(/.*)?|theme|admin/year|logout)$`)

// statusWriter remembers the HTTP status that the page answered with.
type statusWriter struct {
    http.ResponseWriter
    status int
}

func (s *statusWriter) WriteHeader(code int) {
    s.status = code
    s.ResponseWriter.WriteHeader(code)
}

func (s *statusWriter) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func findAuditRule(path string) (*auditRule, int) {
    for i := range auditRules {
        if m := auditRules[i].re.FindStringSubmatch(path); m != nil {
            id := 0
            if len(m) > 1 {
                id, _ = strconv.Atoi(m[1])
            }
            return &auditRules[i], id
        }
    }
    return nil, 0
}

// describe fills in a rule's sentence.
func describe(rl *auditRule, name string, r *http.Request) string {
    text := rl.text
    text = strings.ReplaceAll(text, "{name}", name)
    for _, field := range []string{"name", "title"} {
        token := "{form:" + field + "}"
        if strings.Contains(text, token) {
            v := strings.TrimSpace(r.PostFormValue(field))
            if len([]rune(v)) > 60 {
                v = string([]rune(v)[:60]) + "..."
            }
            text = strings.ReplaceAll(text, token, v)
        }
    }
    return strings.TrimSpace(text)
}

// Audit records who changed what. It wraps the whole site and looks at every form submission
// (POST). Reading pages is not recorded.
func (a *App) Audit(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost || auditSkip.MatchString(r.URL.Path) {
            next.ServeHTTP(w, r)
            return
        }

        who := a.currentUser(r) // the person making the request (nil when logged out)
        rl, id := findAuditRule(r.URL.Path)
        name := ""
        if rl != nil && rl.kind != "" && id > 0 {
            name = models.AuditNameLookup(a.DB, rl.kind, id) // before the action, so deleted records are still named
        }

        sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
        next.ServeHTTP(sw, r)

        entry := models.AuditEntry{At: time.Now(), Method: r.Method, Path: r.URL.Path, Status: sw.status, IP: clientIP(r)}
        switch {
        case r.URL.Path == "/login":
            typed := strings.TrimSpace(r.PostFormValue("username"))
            if len([]rune(typed)) > 50 {
                typed = string([]rune(typed)[:50])
            }
            if sw.status < 400 {
                if u := a.currentUser(r); u != nil {
                    entry.UserID, entry.Username, entry.Role = u.ID, u.Username, u.Role
                }
                entry.Action = "Logged in"
            } else {
                entry.Username = typed
                entry.Action = "Failed login attempt"
                if sw.status == http.StatusTooManyRequests {
                    entry.Action = "Login refused: account locked"
                }
            }
        case who == nil:
            return // an anonymous form post that is not a login: nothing to record
        default:
            entry.UserID, entry.Username, entry.Role = who.ID, who.Username, who.Role
            if rl != nil {
                entry.Action = describe(rl, name, r)
            } else {
                entry.Action = "Submitted " + r.URL.Path
            }
            // a validation error (400, 404, 409...) changed nothing; only successes and refusals matter
            if sw.status >= 400 && sw.status != http.StatusForbidden && sw.status != http.StatusUnauthorized {
                return
            }
            if sw.status >= 400 {
                entry.Action = "Refused: " + entry.Action
            }
        }
        if err := models.AddAudit(a.DB, entry); err != nil {
            log.Println("audit log:", err)
        }
    })
}
