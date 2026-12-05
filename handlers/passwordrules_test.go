package handlers

import "testing"

func TestPasswordProblem(t *testing.T) {
    good := []string{"secret12", "Tr1cky-pass", "my dog 4 life", "পাসওয়ার্ড2026a"}
    for _, p := range good {
        if msg := passwordProblem("rahim", p); msg != "" {
            t.Errorf("%q should be accepted, got %q", p, msg)
        }
    }
    bad := map[string]string{
        "abc123":         "at least 8",
        "abcdefgh":       "letter and one number",
        "12345678":       "letter and one number",
        "rahim2026":      "", // fine: only an exact match with the username is refused
        "Admin123":       "too common",
        "PASSWORD1":      "too common",
        "x1" + string(make([]byte, 80)): "too long",
    }
    for p, want := range bad {
        msg := passwordProblem("rahim", p)
        if want == "" {
            if msg != "" {
                t.Errorf("%q should be accepted, got %q", p, msg)
            }
            continue
        }
        if msg == "" || !contains(msg, want) {
            t.Errorf("%q: got %q, want a message containing %q", p, msg, want)
        }
    }
    if msg := passwordProblem("rahim1234", "RAHIM1234"); msg == "" {
        t.Error("the password may not equal the username, ignoring case")
    }
}

func contains(s, sub string) bool {
    for i := 0; i+len(sub) <= len(s); i++ {
        if s[i:i+len(sub)] == sub {
            return true
        }
    }
    return false
}
