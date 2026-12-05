package handlers

import (
    "html/template"
    "net/http"
    "net/url"
    "strconv"
    "time"

    "github.com/Perseuz43/webtech_project_irfan_rajit/models"
)

type ReminderRow struct {
    models.Reminder
    SMSLink      template.URL // sms:... link, empty when the guardian has no phone number
    LastReminded string       // "never", or for example "12 Nov, 3 days ago"
}

type RemindersPageData struct {
    Rows    []ReminderRow
    Classes []models.Class
    ClassID int
    Total   models.Money
    HideDays int  // hide students reminded within this many days (0 = show everyone)
    Hidden   int  // how many were hidden by that
}

// RemindersPage lists the students whose fees are overdue, each with a ready-written message.
func (a *App) RemindersPage(w http.ResponseWriter, r *http.Request) {
    classes, err := models.ListClasses(a.DB)
    if err != nil {
        a.serverError(w, err)
        return
    }
    classID, _ := strconv.Atoi(r.URL.Query().Get("class_id"))
    known := false
    for _, c := range classes {
        if c.ID == classID {
            known = true
        }
    }
    if !known {
        classID = 0
    }

    now := time.Now()
    today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
    list, err := models.ListReminders(a.DB, classID, today)
    if err != nil {
        a.serverError(w, err)
        return
    }
    last, err := models.LastReminderTimes(a.DB)
    if err != nil {
        a.serverError(w, err)
        return
    }
    d := RemindersPageData{Classes: classes, ClassID: classID}
    if n, err := strconv.Atoi(r.URL.Query().Get("hide")); err == nil && n > 0 && n <= 90 {
        d.HideDays = n
    }
    for _, rm := range list {
        lastText := "never"
        if t, ok := last[rm.StudentID]; ok {
            lastText = t.Local().Format("2 Jan") + ", " + models.DaysAgoText(t, now)
            if d.HideDays > 0 && now.Sub(t) < time.Duration(d.HideDays)*24*time.Hour {
                d.Hidden++
                continue
            }
        }
        rm.Message = models.ReminderMessage(a.schoolInfo().Name, rm)
        row := ReminderRow{Reminder: rm, LastReminded: lastText}
        if rm.Phone != "" {
            row.SMSLink = template.URL("sms:" + url.PathEscape(rm.Phone) + "?body=" + url.QueryEscape(rm.Message))
        }
        d.Rows = append(d.Rows, row)
        d.Total += rm.Total
    }
    a.render(w, r, "reminders", http.StatusOK, PageData{Title: "Fee reminders", Data: d})
}

// ReminderMarkSent notes that the family of a student has been reminded.
func (a *App) ReminderMarkSent(w http.ResponseWriter, r *http.Request) {
    id, ok := pathInt(r, "id")
    if !ok {
        a.NotFound(w, r)
        return
    }
    if _, err := models.GetStudent(a.DB, id); err != nil {
        a.NotFound(w, r)
        return
    }
    now := time.Now()
    today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
    owed := models.Money(0)
    if list, err := models.ListReminders(a.DB, 0, today); err == nil {
        for _, rm := range list {
            if rm.StudentID == id {
                owed = rm.Total
            }
        }
    }
    if err := models.RecordReminder(a.DB, id, a.currentUser(r).ID, owed, now); err != nil {
        a.serverError(w, err)
        return
    }
    back := "/admin/reminders"
    if cid, err := strconv.Atoi(r.PostFormValue("class_id")); err == nil && cid > 0 {
        back += "?class_id=" + strconv.Itoa(cid)
    }
    http.Redirect(w, r, back, http.StatusSeeOther)
}

type ReminderHistoryData struct {
    Log []models.ReminderLog
}

// RemindersHistory lists the latest reminders that were marked as sent.
func (a *App) RemindersHistory(w http.ResponseWriter, r *http.Request) {
    list, err := models.ListReminderLog(a.DB, 200)
    if err != nil {
        a.serverError(w, err)
        return
    }
    a.render(w, r, "reminders_history", http.StatusOK, PageData{Title: "Reminder history", Data: ReminderHistoryData{Log: list}})
}
