package models

import (
    "testing"
    "time"
)

func TestDaysAgoText(t *testing.T) {
    now := time.Date(2026, 11, 27, 15, 0, 0, 0, time.Local)
    cases := map[time.Duration]string{
        1 * time.Hour:        "today",
        20 * time.Hour:       "yesterday",
        30 * time.Hour:       "yesterday",
        3 * 24 * time.Hour:   "3 days ago",
        40 * 24 * time.Hour:  "40 days ago",
    }
    for ago, want := range cases {
        if got := DaysAgoText(now.Add(-ago), now); got != want {
            t.Errorf("%v ago: got %q, want %q", ago, got, want)
        }
    }
}
