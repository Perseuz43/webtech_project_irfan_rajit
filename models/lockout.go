package models

import "time"

// LockStatus decides whether an account is locked, from the times of its recent failed
// logins (newest first). After MaxFailedLogins wrong passwords inside LockWindow the account
// stays locked until the oldest of those failures is LockWindow old, which is when the count
// drops below the limit again.
func LockStatus(failures []time.Time, now time.Time) (locked bool, until time.Time) {
    if len(failures) < MaxFailedLogins {
        return false, time.Time{}
    }
    until = failures[MaxFailedLogins-1].Add(LockWindow)
    return until.After(now), until
}
