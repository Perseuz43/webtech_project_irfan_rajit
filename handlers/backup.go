package handlers

import (
    "log"
    "net/http"
    "os"
    "path/filepath"
    "time"

    "github.com/Perseuz43/webtech_project_irfan_rajit/models"
)

type BackupPageData struct {
    Size    string
    Enabled bool
    Keep    int
    Dir     string
    Files   []models.BackupFile
    Notice  string
}

func (a *App) BackupPage(w http.ResponseWriter, r *http.Request) {
    size, err := models.DatabaseSize(a.DB)
    if err != nil {
        a.serverError(w, err)
        return
    }
    d := BackupPageData{Size: models.HumanSize(size), Enabled: a.backupsEnabled(), Keep: a.BackupKeep, Dir: a.BackupDir}
    if d.Enabled {
        if d.Files, err = models.ListBackups(a.BackupDir); err != nil {
            a.serverError(w, err)
            return
        }
    }
    if r.URL.Query().Get("made") == "1" {
        d.Notice = "A backup was made."
    }
    a.render(w, r, "backup", http.StatusOK, PageData{Title: "Backup", Data: d})
}

func (a *App) backupsEnabled() bool { return a.BackupDir != "" && a.BackupDir != "off" }

// BackupNow makes a backup in the backups folder straight away.
func (a *App) BackupNow(w http.ResponseWriter, r *http.Request) {
    if !a.backupsEnabled() {
        http.Error(w, "Automatic backups are switched off (BACKUP_DIR=off)", http.StatusConflict)
        return
    }
    if err := a.makeStoredBackup(); err != nil {
        a.serverError(w, err)
        return
    }
    http.Redirect(w, r, "/admin/backup?made=1", http.StatusSeeOther)
}

// BackupFileDownload sends one stored backup. The name is checked first, so only our own
// backup files can ever be read.
func (a *App) BackupFileDownload(w http.ResponseWriter, r *http.Request) {
    name := r.PathValue("name")
    if !a.backupsEnabled() || !models.ValidBackupName(name) {
        a.NotFound(w, r)
        return
    }
    path := filepath.Join(a.BackupDir, name)
    if _, err := os.Stat(path); err != nil {
        a.NotFound(w, r)
        return
    }
    w.Header().Set("Content-Type", "application/octet-stream")
    w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
    w.Header().Set("Cache-Control", "no-store")
    http.ServeFile(w, r, path)
}

// makeStoredBackup writes a backup into the folder and removes the oldest ones.
func (a *App) makeStoredBackup() error {
    name, err := models.CreateBackup(a.DB, a.BackupDir, time.Now())
    if err != nil {
        return err
    }
    log.Println("backup saved:", filepath.Join(a.BackupDir, name))
    return models.PruneBackups(a.BackupDir, a.BackupKeep)
}

// StartBackups makes a backup when the program starts (if the newest is over a day old) and
// then checks once an hour, so the school has a fresh copy every day without anyone remembering.
func (a *App) StartBackups() {
    if !a.backupsEnabled() {
        log.Println("Automatic backups are off (BACKUP_DIR=off)")
        return
    }
    check := func() {
        due, err := models.NeedsBackup(a.BackupDir, time.Now(), 24*time.Hour)
        if err == nil && due {
            err = a.makeStoredBackup()
        }
        if err != nil {
            log.Println("automatic backup failed:", err)
        }
    }
    check()
    go func() {
        for range time.Tick(time.Hour) {
            check()
        }
    }()
}

// BackupDownload makes a fresh copy of the database and sends it to the admin as a file.
func (a *App) BackupDownload(w http.ResponseWriter, r *http.Request) {
    dir, err := os.MkdirTemp("", "school-backup-")
    if err != nil {
        a.serverError(w, err)
        return
    }
    defer os.RemoveAll(dir) // the temporary copy is deleted as soon as it has been sent

    file := filepath.Join(dir, "school.db")
    if err := models.BackupTo(a.DB, file); err != nil {
        a.serverError(w, err)
        return
    }
    name := "school-backup-" + time.Now().Format("2006-01-02-1504") + ".db"
    w.Header().Set("Content-Type", "application/octet-stream")
    w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
    w.Header().Set("Cache-Control", "no-store")
    http.ServeFile(w, r, file)
    log.Println("backup downloaded by", a.currentUser(r).Username)
}
