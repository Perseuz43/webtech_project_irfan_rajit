package models

import (
    "testing"
    "time"
)

func TestLockStatus(t *testing.T) {
    now := time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)
    ago := func(m int) time.Time { return now.Add(-time.Duration(m) * time.Minute) }

    if locked, _ := LockStatus(nil, now); locked {
        t.Error("no failures: not locked")
    }
    if locked, _ := LockStatus([]time.Time{ago(1), ago(2), ago(3), ago(4)}, now); locked {
        t.Error("4 failures: not locked yet")
    }
    locked, until := LockStatus([]time.Time{ago(1), ago(2), ago(3), ago(4), ago(5)}, now)
    if !locked {
        t.Fatal("5 failures in the window: locked")
    }
    if want := ago(5).Add(LockWindow); !until.Equal(want) {
        t.Errorf("locked until %v, want %v (the oldest of the five plus the window)", until, want)
    }
    // many more failures than the limit: the lock still ends when the 5th newest expires
    many := []time.Time{ago(1), ago(1), ago(2), ago(2), ago(3), ago(9), ago(10)}
    if _, until := LockStatus(many, now); !until.Equal(ago(3).Add(LockWindow)) {
        t.Errorf("until = %v", until)
    }
    // failures that are all old enough to have fallen out of the window are not returned by
    // the database, but if they are passed in, an expired lock is not a lock
    old := []time.Time{ago(30), ago(31), ago(32), ago(33), ago(34)}
    if locked, _ := LockStatus(old, now); locked {
        t.Error("expired failures must not lock the account")
    }
}
