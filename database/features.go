package database

import (
    "database/sql"
    _ "embed"
)

// Tables for the modules added after the first release. Each module adds one step here.

//go:embed schema_photos.sql
var photosSchema string

//go:embed schema_details.sql
var detailsSchema string

//go:embed schema_remarks.sql
var remarksSchema string

//go:embed schema_timetable.sql
var timetableSchema string

//go:embed schema_homework.sql
var homeworkSchema string

//go:embed schema_events.sql
var eventsSchema string

//go:embed schema_years.sql
var yearsSchema string

//go:embed schema_security.sql
var securitySchema string

//go:embed schema_logins.sql
var loginsSchema string

//go:embed schema_messages.sql
var messagesSchema string

//go:embed schema_audit.sql
var auditSchema string

//go:embed schema_reminders.sql
var remindersSchema string

//go:embed schema_onlinepay.sql
var onlinePaySchema string

// MigrateFeatures creates the tables of the extra modules if they do not exist yet.
func MigrateFeatures(db *sql.DB) error {
    steps := []string{
        photosSchema,
        detailsSchema,
        remarksSchema,
        timetableSchema,
        homeworkSchema,
        eventsSchema,
        yearsSchema,
        securitySchema,
        loginsSchema,
        messagesSchema,
        auditSchema,
        remindersSchema,
        onlinePaySchema,
    }
    for _, s := range steps {
        if _, err := db.Exec(s); err != nil {
            return err
        }
    }
    return nil
}
