package models

import (
    "strings"
    "testing"
)

func TestReminderMessage(t *testing.T) {
    r := Reminder{
        Student: "Rahim Uddin", Roll: 4, Class: "Class 6", Guardian: "Karim Uddin", Total: 2500,
        Items: []ReminderItem{{FeeName: "Tuition fee - September", DueDate: "2026-09-10", Due: 1500}, {FeeName: "Exam fee", DueDate: "2026-10-10", Due: 1000}},
    }
    msg := ReminderMessage("Model School", r)
    for _, want := range []string{"Dear Karim Uddin", "Model School", "Rahim Uddin (Class 6, roll 4)", "Tuition fee - September Tk 1,500 (due 2026-09-10)", "Exam fee Tk 1,000", "Total due: Tk 2,500", "already paid"} {
        if !strings.Contains(msg, want) {
            t.Errorf("message is missing %q:\n%s", want, msg)
        }
    }
    if strings.Contains(msg, "\n") {
        t.Error("an SMS should be one paragraph")
    }
    r.Guardian = "  "
    if !strings.Contains(ReminderMessage("S", r), "Dear Parent/Guardian") {
        t.Error("a missing guardian name falls back to Parent/Guardian")
    }
}
