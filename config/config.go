package config

import "os"

type Config struct {
    Port          string
    DBPath        string
    AdminPassword string

    // AdminPasswordIsDefault is true when ADMIN_PASSWORD was not set, so the well-known
    // default is in use and must be changed at the first login.
    AdminPasswordIsDefault bool
}

// Load reads settings from environment variables, with sensible defaults.
func Load() Config {
    return Config{
        Port:          getEnv("PORT", "8080"),
        DBPath:        getEnv("DB_PATH", "school.db"),
        AdminPassword: getEnv("ADMIN_PASSWORD", "admin123"),

        AdminPasswordIsDefault: os.Getenv("ADMIN_PASSWORD") == "",
    }
}

func getEnv(key, fallback string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return fallback
}
