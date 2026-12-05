package handlers

import (
    "html/template"
    "net/http"
    "net/url"
    "strconv"
    "strings"
    "time"

    "github.com/Perseuz43/webtech_project_irfan_rajit/models"
)

const auditPerPage = 50

type AuditPageData struct {
    Entries  []models.AuditEntry
    Total    int
    Page     int
    Pages    int
    Filter   AuditFormValues
    Query    string // the filters as a query string (empty when there are none)
    QueryURL template.URL // the same, marked safe so "=" is not escaped inside a link
    PrevPage int
    NextPage int
}

// AuditFormValues are the filters as typed.
type AuditFormValues struct {
    User, Text, From, To string
    Refused              bool
}

func validDate(s string) string {
    if _, err := time.Parse("2006-01-02", s); err != nil {
        return ""
    }
    return s
}

// auditFilter reads the filters from the address.
func auditFilter(r *http.Request) (AuditFormValues, models.AuditFilter) {
    q := r.URL.Query()
    v := AuditFormValues{
        User:    strings.TrimSpace(q.Get("user")),
        Text:    strings.TrimSpace(q.Get("q")),
        From:    validDate(q.Get("from")),
        To:      validDate(q.Get("to")),
        Refused: q.Get("refused") == "1",
    }
    if len(v.User) > 50 {
        v.User = v.User[:50]
    }
    if len(v.Text) > 80 {
        v.Text = v.Text[:80]
    }
    return v, models.AuditFilter{Username: v.User, Text: v.Text, From: v.From, To: v.To, Refused: v.Refused}
}

func (v AuditFormValues) query() string {
    p := url.Values{}
    if v.User != "" {
        p.Set("user", v.User)
    }
    if v.Text != "" {
        p.Set("q", v.Text)
    }
    if v.From != "" {
        p.Set("from", v.From)
    }
    if v.To != "" {
        p.Set("to", v.To)
    }
    if v.Refused {
        p.Set("refused", "1")
    }
    return p.Encode()
}

// AuditPage shows the audit log, one page at a time, with filters.
func (a *App) AuditPage(w http.ResponseWriter, r *http.Request) {
    values, filter := auditFilter(r)
    page, _ := strconv.Atoi(r.URL.Query().Get("page"))
    if page < 1 {
        page = 1
    }
    filter.Limit = auditPerPage
    filter.Offset = (page - 1) * auditPerPage

    entries, total, err := models.ListAudit(a.DB, filter)
    if err != nil {
        a.serverError(w, err)
        return
    }
    pages := (total + auditPerPage - 1) / auditPerPage
    if pages < 1 {
        pages = 1
    }
    d := AuditPageData{Entries: entries, Total: total, Page: page, Pages: pages, Filter: values, Query: values.query(), QueryURL: template.URL(values.query())}
    if page > 1 {
        d.PrevPage = page - 1
    }
    if page < pages {
        d.NextPage = page + 1
    }
    a.render(w, r, "audit", http.StatusOK, PageData{Title: "Audit log", Data: d})
}

// AuditExport downloads the filtered log as a CSV file (the newest 5000 entries at most).
func (a *App) AuditExport(w http.ResponseWriter, r *http.Request) {
    _, filter := auditFilter(r)
    filter.Limit = 5000
    entries, _, err := models.ListAudit(a.DB, filter)
    if err != nil {
        a.serverError(w, err)
        return
    }
    rows := make([][]string, 0, len(entries))
    for _, e := range entries {
        result := "done"
        if e.Refused() {
            result = "refused"
        }
        rows = append(rows, []string{e.At.Local().Format("2006-01-02 15:04:05"), e.Username, e.Role, e.Action, result, e.IP})
    }
    sendCSV(w, "audit-log", []string{"when", "user", "role", "action", "result", "ip address"}, rows)
}
