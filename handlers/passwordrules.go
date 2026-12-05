package handlers

import (
    "strings"
    "unicode"
)

const (
    minPasswordLength = 8
    maxPasswordLength = 72 // bcrypt only reads the first 72 bytes
)

// commonPasswords are the guesses attackers try first. A password on this list is refused,
// even when it looks long enough.
var commonPasswords = map[string]bool{
    "password": true, "password1": true, "password123": true, "passw0rd": true, "12345678": true,
    "123456789": true, "1234567890": true, "11111111": true, "00000000": true, "qwerty123": true,
    "qwertyuiop": true, "abcd1234": true, "abc12345": true, "admin123": true, "admin1234": true,
    "letmein1": true, "iloveyou": true, "welcome1": true, "welcome123": true, "school123": true,
    "student123": true, "teacher123": true, "changeme": true, "changeme1": true, "1q2w3e4r": true,
    "bangladesh": true, "bangladesh1": true,
}

// passwordProblem returns what is wrong with a new password, or "" when it is acceptable.
// The rules are checked on the server, so they cannot be skipped from the browser.
func passwordProblem(username, password string) string {
    switch {
    case len(password) < minPasswordLength:
        return "The password must be at least 8 characters"
    case len(password) > maxPasswordLength:
        return "The password is too long (max 72 characters)"
    }
    var letter, digit bool
    for _, r := range password {
        switch {
        case unicode.IsLetter(r):
            letter = true
        case unicode.IsDigit(r):
            digit = true
        }
    }
    switch {
    case !letter || !digit:
        return "The password needs at least one letter and one number"
    case strings.EqualFold(password, username):
        return "The password cannot be the same as the username"
    case commonPasswords[strings.ToLower(password)]:
        return "That password is too common and easy to guess. Please choose another"
    }
    return ""
}
