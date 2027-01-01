// Package domain holds the entities and their rules. It is pure: standard
// library only, no I/O, no clock.
package domain

import (
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

type User struct {
	ID       int64
	Name     string
	Email    string
	Password string // bcrypt hash
	// SessionVersion is in every session cookie: bumping it signs out
	// every device.
	SessionVersion int64
	CreatedAt      time.Time
}

// NormalizeEmail is the form every address is stored and compared in.
func NormalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// ValidEmail reports whether email (normalized) is a plain address with a
// domain that has a dot.
func ValidEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email && strings.Contains(email[strings.LastIndexByte(email, '@'):], ".")
}

// EmailMessage checks an address typed in a form; empty when it's fine.
func EmailMessage(email string) string {
	switch {
	case email == "":
		return "Saisissez votre adresse e-mail."
	case !ValidEmail(email):
		return "Cette adresse e-mail n'est pas valide."
	}
	return ""
}

// NameMessage checks a user's name; empty when it's fine.
func NameMessage(name string) string {
	switch {
	case name == "":
		return "Saisissez votre nom."
	case utf8.RuneCountInString(name) > 255:
		return "Le nom ne peut pas dépasser 255 caractères."
	}
	return ""
}

// PasswordMessage checks a new password and its confirmation; empty when
// they are fine.
func PasswordMessage(password, confirmation string) string {
	switch {
	case password == "":
		return "Choisissez un mot de passe."
	case utf8.RuneCountInString(password) < 8:
		return "Le mot de passe doit contenir au moins 8 caractères."
	case len(password) > 72: // bcrypt reads no further
		return "Le mot de passe ne peut pas dépasser 72 octets."
	case password != confirmation:
		return "Les deux mots de passe sont différents."
	}
	return ""
}
