package handlers

import (
    "errors"
    "log"
    "net"
    "net/http"
    "strconv"
    "strings"
    "time"

    "golang.org/x/crypto/bcrypt"

    "github.com/Perseuz43/webtech_project_irfan_rajit/models"
)

func (a *App) Home(w http.ResponseWriter, r *http.Request) {
    if a.currentUser(r) != nil {
        http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
        return
    }
    a.render(w, r, "home", http.StatusOK, PageData{Title: "School Management System"})
}

func (a *App) LoginForm(w http.ResponseWriter, r *http.Request) {
    if a.currentUser(r) != nil {
        http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
        return
    }
    a.render(w, r, "login", http.StatusOK, PageData{Title: "Login"})
}

func (a *App) Login(w http.ResponseWriter, r *http.Request) {
    if err := r.ParseForm(); err != nil {
        http.Error(w, "Bad request", http.StatusBadRequest)
        return
    }
    username := strings.TrimSpace(r.PostFormValue("username"))
    password := r.PostFormValue("password")

    // too many wrong passwords: refuse everything (even the right password) until the lock runs out
    failures, err := models.RecentFailedLogins(a.DB, username, time.Now())
    if err != nil {
        log.Println("login error:", err)
        http.Error(w, "Internal server error", http.StatusInternalServerError)
        return
    }
    if locked, until := models.LockStatus(failures, time.Now()); locked {
        minutes := int(time.Until(until).Minutes()) + 1
        w.Header().Set("Retry-After", strconv.Itoa(minutes*60))
        a.render(w, r, "login", http.StatusTooManyRequests, PageData{Title: "Login", Error: lockedMessage(minutes)})
        return
    }

    user, err := models.GetUserByUsername(a.DB, username)
    if err == nil {
        err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
    }
    if err != nil {
        if errors.Is(err, models.ErrNotFound) || errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
            a.noteFailedLogin(r, username)
            // same message for both cases, so attackers cannot tell which usernames exist
            a.render(w, r, "login", http.StatusUnauthorized, PageData{Title: "Login", Error: "Invalid username or password"})
            return
        }
        log.Println("login error:", err)
        http.Error(w, "Internal server error", http.StatusInternalServerError)
        return
    }

    if err := models.ClearFailedLogins(a.DB, username); err != nil {
        log.Println("login error:", err)
    }

    // new session ID on login protects against session fixation
    if err := a.Sessions.RenewToken(r.Context()); err != nil {
        log.Println("session error:", err)
        http.Error(w, "Internal server error", http.StatusInternalServerError)
        return
    }
    a.Sessions.Put(r.Context(), "user_id", user.ID)
    a.Sessions.Put(r.Context(), "username", user.Username)
    a.Sessions.Put(r.Context(), "role", user.Role)
    must, err := models.MustChange(a.DB, user.ID)
    if err != nil {
        log.Println("login error:", err)
        http.Error(w, "Internal server error", http.StatusInternalServerError)
        return
    }
    a.Sessions.Put(r.Context(), "must_change", must)
    previous, err := models.RecordLogin(a.DB, user.ID, time.Now())
    if err != nil {
        log.Println("recording login time:", err)
    }
    a.Sessions.Put(r.Context(), "last_login_prev", previous)
	a.Sessions.Put(r.Context(), "theme", a.loadTheme(r, user.ID))

    http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (a *App) Logout(w http.ResponseWriter, r *http.Request) {
    if err := a.Sessions.Destroy(r.Context()); err != nil {
        log.Println("logout error:", err)
    }
    http.Redirect(w, r, "/login", http.StatusSeeOther)
}


func (a *App) AdminHome(w http.ResponseWriter, r *http.Request) {
    a.render(w, r, "admin", http.StatusOK, PageData{Title: "Admin Area"})
}

// clientIP is the address the request came from (without the port).
func clientIP(r *http.Request) string {
    host, _, err := net.SplitHostPort(r.RemoteAddr)
    if err != nil {
        return r.RemoteAddr
    }
    return host
}

// noteFailedLogin remembers a wrong password so repeated guessing can be spotted.
func (a *App) noteFailedLogin(r *http.Request, username string) {
    now := time.Now()
    if err := models.RecordFailedLogin(a.DB, username, clientIP(r), now); err != nil {
        log.Println("recording failed login:", err)
    }
    if err := models.ForgetOldLoginAttempts(a.DB, now); err != nil {
        log.Println("cleaning login attempts:", err)
    }
}

func lockedMessage(minutes int) string {
    unit := "minutes"
    if minutes == 1 {
        unit = "minute"
    }
    return "Too many wrong passwords. For safety this account is locked for about " +
        strconv.Itoa(minutes) + " more " + unit + ". Please wait, or ask the administrator to unlock it."
}
