package config

import (
    "os"
    "strconv"
)

type Config struct {
    Port          string
    DBPath        string
    AdminPassword string

    // AdminPasswordIsDefault is true when ADMIN_PASSWORD was not set, so the well-known
    // default is in use and must be changed at the first login.
    AdminPasswordIsDefault bool

    // DemoData (DEMO_DATA=1) fills an empty database with an example school at startup.
    DemoData bool

    // BackupDir is where automatic daily backups are kept ("off" turns them off) and
    // BackupKeep is how many of the newest ones to keep.
    BackupDir  string
    BackupKeep int
}

// Load reads settings from environment variables, with sensible defaults.
func Load() Config {
    return Config{
        Port:          getEnv("PORT", "8080"),
        DBPath:        getEnv("DB_PATH", "school.db"),
        AdminPassword: getEnv("ADMIN_PASSWORD", "admin123"),

        AdminPasswordIsDefault: os.Getenv("ADMIN_PASSWORD") == "",
        DemoData:               os.Getenv("DEMO_DATA") == "1" || os.Getenv("DEMO_DATA") == "true",
        BackupDir:              getEnv("BACKUP_DIR", "backups"),
        BackupKeep:             getEnvInt("BACKUP_KEEP", 7),
    }
}

func getEnv(key, fallback string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return fallback
}

func getEnvInt(key string, fallback int) int {
    if v, err := strconv.Atoi(os.Getenv(key)); err == nil && v > 0 {
        return v
    }
    return fallback
}
