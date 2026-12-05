package handlers

import (
    "errors"
    "net/http"
    "strconv"
    "strings"
    "unicode/utf8"

    "github.com/Perseuz43/webtech_project_irfan_rajit/models"
)

type MessageFormData struct {
    Recipients []models.Recipient
    To         int
    Subject    string
    Body       string
    MaxSubject int
    MaxBody    int
}

type SentData struct {
    Messages []models.Message
    Notice   string
}

// canMessage: students cannot send messages.
func canMessage(role string) bool { return role == "admin" || role == "teacher" || role == "parent" }

func (a *App) renderMessageForm(w http.ResponseWriter, r *http.Request, status int, f MessageFormData, msg string) {
    u := a.currentUser(r)
    recipients, err := models.MessageRecipients(a.DB, u.Role, u.ID)
    if err != nil {
        a.serverError(w, err)
        return
    }
    f.Recipients = recipients
    f.MaxSubject, f.MaxBody = models.MaxMessageSubject, models.MaxMessageBody
    a.render(w, r, "message_form", status, PageData{Title: "New message", Error: msg, Data: f})
}

func (a *App) MessageNewForm(w http.ResponseWriter, r *http.Request) {
    if !canMessage(a.currentUser(r).Role) {
        http.Error(w, "Forbidden", http.StatusForbidden)
        return
    }
    f := MessageFormData{}
    if n, err := strconv.Atoi(r.URL.Query().Get("to")); err == nil {
        f.To = n
    }
    a.renderMessageForm(w, r, http.StatusOK, f, "")
}

func (a *App) MessageSend(w http.ResponseWriter, r *http.Request) {
    u := a.currentUser(r)
    if !canMessage(u.Role) {
        http.Error(w, "Forbidden", http.StatusForbidden)
        return
    }
    to, _ := strconv.Atoi(r.PostFormValue("to"))
    form := MessageFormData{
        To:      to,
        Subject: strings.TrimSpace(r.PostFormValue("subject")),
        Body:    strings.TrimSpace(r.PostFormValue("body")),
    }
    fail := func(msg string) { a.renderMessageForm(w, r, http.StatusBadRequest, form, msg) }

    recipients, err := models.MessageRecipients(a.DB, u.Role, u.ID)
    if err != nil {
        a.serverError(w, err)
        return
    }
    allowed := false
    for _, rc := range recipients {
        if rc.UserID == to {
            allowed = true
        }
    }
    switch {
    case !allowed:
        fail("Please choose who the message is for. You can only write to the people in the list")
        return
    case form.Subject == "":
        fail("Please write a subject")
        return
    case utf8.RuneCountInString(form.Subject) > models.MaxMessageSubject:
        fail("The subject is too long (max " + strconv.Itoa(models.MaxMessageSubject) + " characters)")
        return
    case form.Body == "":
        fail("Please write your message")
        return
    case utf8.RuneCountInString(form.Body) > models.MaxMessageBody:
        fail("The message is too long (max " + strconv.Itoa(models.MaxMessageBody) + " characters)")
        return
    }
    if _, err := models.SendMessage(a.DB, u.ID, to, form.Subject, form.Body, 0); err != nil {
        a.serverError(w, err)
        return
    }
    http.Redirect(w, r, "/messages/sent?sent=1", http.StatusSeeOther)
}

func (a *App) MessagesSent(w http.ResponseWriter, r *http.Request) {
    u := a.currentUser(r)
    if !canMessage(u.Role) {
        http.Error(w, "Forbidden", http.StatusForbidden)
        return
    }
    list, err := models.ListSent(a.DB, u.ID)
    if err != nil {
        a.serverError(w, err)
        return
    }
    msg := ""
    if r.URL.Query().Get("sent") == "1" {
        msg = "Your message was sent."
    }
    a.render(w, r, "messages_sent", http.StatusOK, PageData{Title: "Sent messages", Data: SentData{Messages: list, Notice: msg}})
}

type InboxData struct {
    Messages []models.Message
    Unread   int
}

func (a *App) MessagesInbox(w http.ResponseWriter, r *http.Request) {
    u := a.currentUser(r)
    list, err := models.ListInbox(a.DB, u.ID)
    if err != nil {
        a.serverError(w, err)
        return
    }
    unread := 0
    for _, m := range list {
        if !m.Read {
            unread++
        }
    }
    a.render(w, r, "messages_inbox", http.StatusOK, PageData{Title: "Messages", Data: InboxData{Messages: list, Unread: unread}})
}

type MessageShowData struct {
    Subject  string
    Thread   []models.Message
    ID       int // the message whose address was opened (replies are posted to it)
    Other    string
    MaxBody  int
    Draft    string
}

func (a *App) renderThread(w http.ResponseWriter, r *http.Request, status int, m *models.Message, draft, msg string) {
    u := a.currentUser(r)
    thread, err := models.GetThread(a.DB, m.ThreadID, u.ID)
    if err != nil {
        a.serverError(w, err)
        return
    }
    if n := len(thread); n > 0 {
        thread[n-1].Last = true
    }
    a.render(w, r, "message_show", status, PageData{Title: m.Subject, Error: msg, Data: MessageShowData{
        Subject: m.Subject, Thread: thread, ID: m.ID, Other: m.OtherName, MaxBody: models.MaxMessageBody, Draft: draft,
    }})
}

func (a *App) loadMessageFromPath(w http.ResponseWriter, r *http.Request) (*models.Message, bool) {
    u := a.currentUser(r)
    id, ok := pathInt(r, "id")
    if !ok {
        a.NotFound(w, r)
        return nil, false
    }
    m, err := models.GetMessageFor(a.DB, id, u.ID)
    if errors.Is(err, models.ErrMessageNotFound) {
        a.NotFound(w, r)
        return nil, false
    }
    if err != nil {
        a.serverError(w, err)
        return nil, false
    }
    return m, true
}

// MessageShow opens a message together with the rest of its conversation.
func (a *App) MessageShow(w http.ResponseWriter, r *http.Request) {
    m, ok := a.loadMessageFromPath(w, r)
    if !ok {
        return
    }
    if err := models.MarkThreadRead(a.DB, m.ThreadID, a.currentUser(r).ID); err != nil {
        a.serverError(w, err)
        return
    }
    a.renderThread(w, r, http.StatusOK, m, "", "")
}

// MessageReply answers a conversation. It goes to the other person in it.
func (a *App) MessageReply(w http.ResponseWriter, r *http.Request) {
    u := a.currentUser(r)
    m, ok := a.loadMessageFromPath(w, r)
    if !ok {
        return
    }
    body := strings.TrimSpace(r.PostFormValue("body"))
    switch {
    case body == "":
        a.renderThread(w, r, http.StatusBadRequest, m, body, "Please write your reply")
        return
    case utf8.RuneCountInString(body) > models.MaxMessageBody:
        a.renderThread(w, r, http.StatusBadRequest, m, body, "The reply is too long (max "+strconv.Itoa(models.MaxMessageBody)+" characters)")
        return
    }
    subject := m.Subject
    if !strings.HasPrefix(strings.ToLower(subject), "re:") {
        subject = "Re: " + subject
    }
    if utf8.RuneCountInString(subject) > models.MaxMessageSubject {
        subject = string([]rune(subject)[:models.MaxMessageSubject])
    }
    if _, err := models.SendMessage(a.DB, u.ID, m.OtherID, subject, body, m.ThreadID); err != nil {
        a.serverError(w, err)
        return
    }
    http.Redirect(w, r, "/messages/"+strconv.Itoa(m.ID)+"?replied=1#last", http.StatusSeeOther)
}

// MessageDelete removes a whole conversation from the logged-in user's mailbox.
func (a *App) MessageDelete(w http.ResponseWriter, r *http.Request) {
    m, ok := a.loadMessageFromPath(w, r)
    if !ok {
        return
    }
    if err := models.DeleteThreadFor(a.DB, m.ThreadID, a.currentUser(r).ID); err != nil {
        a.serverError(w, err)
        return
    }
    http.Redirect(w, r, "/messages", http.StatusSeeOther)
}

// loadUnread fills the unread-message badge in the menu for people who can use messages.
func (a *App) loadUnread(u *SessionUser) int {
    if u == nil || !canMessage(u.Role) {
        return 0
    }
    n, err := models.UnreadCount(a.DB, u.ID)
    if err != nil {
        return 0
    }
    return n
}
