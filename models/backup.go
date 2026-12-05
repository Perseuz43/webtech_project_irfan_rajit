package models

import (
    "database/sql"
    "fmt"
    "os"
    "path/filepath"
    "regexp"
    "sort"
    "strings"
    "time"
)

// BackupTo writes a complete, consistent copy of the database to a new file. The file must not
// exist yet. This works while the website is running: SQLite makes a clean snapshot.
func BackupTo(db *sql.DB, path string) error {
    if strings.Contains(path, "'") {
        return fmt.Errorf("backup path may not contain a quote")
    }
    _, err := db.Exec("VACUUM INTO '" + path + "'")
    return err
}

// DatabaseSize is the size of the database in bytes.
func DatabaseSize(db *sql.DB) (int64, error) {
    var pages, size int64
    if err := db.QueryRow("PRAGMA page_count").Scan(&pages); err != nil {
        return 0, err
    }
    if err := db.QueryRow("PRAGMA page_size").Scan(&size); err != nil {
        return 0, err
    }
    return pages * size, nil
}

// HumanSize turns bytes into "1.4 MB".
func HumanSize(n int64) string {
    const unit = 1024
    if n < unit {
        return fmt.Sprintf("%d B", n)
    }
    div, exp := int64(unit), 0
    for m := n / unit; m >= unit; m /= unit {
        div *= unit
        exp++
    }
    return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGT"[exp])
}

// ---- stored backups (the "backups" folder) ----

var backupNameRe = regexp.MustCompile(`^school-\d{4}-\d{2}-\d{2}-\d{6}\.db$`)

// ValidBackupName says whether a name looks like one of our backup files. It is used before a
// file is read, so a made-up name such as "../school.db" can never reach another file.
func ValidBackupName(name string) bool { return backupNameRe.MatchString(name) }

// BackupName is the file name of a backup made at the given time.
func BackupName(t time.Time) string { return "school-" + t.Format("2006-01-02-150405") + ".db" }

type BackupFile struct {
    Name     string
    Size     string
    Modified string
    At       time.Time
}

// ListBackups returns the backups in a folder, newest first. A missing folder is not an error.
func ListBackups(dir string) ([]BackupFile, error) {
    entries, err := os.ReadDir(dir)
    if os.IsNotExist(err) {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }
    var list []BackupFile
    for _, e := range entries {
        if e.IsDir() || !ValidBackupName(e.Name()) {
            continue
        }
        info, err := e.Info()
        if err != nil {
            continue
        }
        list = append(list, BackupFile{Name: e.Name(), Size: HumanSize(info.Size()),
            Modified: info.ModTime().Local().Format("2 Jan 2006, 15:04"), At: info.ModTime()})
    }
    sort.Slice(list, func(i, j int) bool { return list[i].Name > list[j].Name }) // names sort by date
    return list, nil
}

// CreateBackup writes a new backup into the folder and returns its name.
func CreateBackup(db *sql.DB, dir string, now time.Time) (string, error) {
    if err := os.MkdirAll(dir, 0o700); err != nil {
        return "", err
    }
    name := BackupName(now)
    if err := BackupTo(db, filepath.Join(dir, name)); err != nil {
        return "", err
    }
    return name, nil
}

// PruneBackups deletes the oldest backups so that only the newest keep files remain.
func PruneBackups(dir string, keep int) error {
    list, err := ListBackups(dir)
    if err != nil || keep < 1 || len(list) <= keep {
        return err
    }
    for _, b := range list[keep:] {
        if err := os.Remove(filepath.Join(dir, b.Name)); err != nil {
            return err
        }
    }
    return nil
}

// NeedsBackup is true when the folder has no backup newer than maxAge.
func NeedsBackup(dir string, now time.Time, maxAge time.Duration) (bool, error) {
    list, err := ListBackups(dir)
    if err != nil {
        return false, err
    }
    return len(list) == 0 || now.Sub(list[0].At) > maxAge, nil
}
