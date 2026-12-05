package models

import (
    "os"
    "path/filepath"
    "testing"
    "time"
)

func TestValidBackupName(t *testing.T) {
    good := []string{"school-2026-11-27-153012.db", BackupName(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))}
    bad := []string{"", "school.db", "../school.db", "school-2026-11-27-153012.db/", "school-2026-11-27.db", "/etc/passwd", "school-2026-11-27-153012.db.bak", "x-school-2026-11-27-153012.db"}
    for _, n := range good {
        if !ValidBackupName(n) {
            t.Errorf("%q should be valid", n)
        }
    }
    for _, n := range bad {
        if ValidBackupName(n) {
            t.Errorf("%q must be refused", n)
        }
    }
}

func TestBackupFolderRotation(t *testing.T) {
    dir := t.TempDir()
    if list, err := ListBackups(filepath.Join(dir, "missing")); err != nil || list != nil {
        t.Fatalf("a missing folder is simply empty: %v %v", list, err)
    }
    now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.Local)
    need, _ := NeedsBackup(dir, now, 24*time.Hour)
    if !need {
        t.Error("an empty folder needs a backup")
    }
    for i := 0; i < 5; i++ {
        name := BackupName(now.AddDate(0, 0, -i))
        path := filepath.Join(dir, name)
        os.WriteFile(path, []byte("data"), 0o600)
        os.Chtimes(path, now.AddDate(0, 0, -i), now.AddDate(0, 0, -i))
    }
    os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("not a backup"), 0o600)
    list, _ := ListBackups(dir)
    if len(list) != 5 || list[0].Name != BackupName(now) {
        t.Fatalf("want 5 backups, newest first; got %d, first %v", len(list), list)
    }
    if need, _ := NeedsBackup(dir, now.Add(time.Hour), 24*time.Hour); need {
        t.Error("a backup from an hour ago is recent enough")
    }
    if need, _ := NeedsBackup(dir, now.Add(25*time.Hour), 24*time.Hour); !need {
        t.Error("a backup from 25 hours ago is too old")
    }
    if err := PruneBackups(dir, 3); err != nil {
        t.Fatal(err)
    }
    list, _ = ListBackups(dir)
    if len(list) != 3 || list[2].Name != BackupName(now.AddDate(0, 0, -2)) {
        t.Errorf("only the 3 newest should remain, got %v", list)
    }
    if _, err := os.Stat(filepath.Join(dir, "notes.txt")); err != nil {
        t.Error("files that are not backups must never be deleted")
    }
}

func TestHumanSize(t *testing.T) {
    for n, want := range map[int64]string{500: "500 B", 2048: "2.0 KB", 5 * 1024 * 1024: "5.0 MB"} {
        if got := HumanSize(n); got != want {
            t.Errorf("HumanSize(%d) = %q, want %q", n, got, want)
        }
    }
}
