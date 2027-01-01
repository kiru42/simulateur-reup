package domain

import "errors"

// ErrNotFound is returned when something doesn't exist, or belongs to
// someone else: other users' things stay invisible rather than forbidden.
var ErrNotFound = errors.New("not found")

// ErrEmailTaken is returned when an account already has the address.
var ErrEmailTaken = errors.New("email already taken")

// FieldErrors are a form's errors, by field. The first message for a field
// wins.
type FieldErrors map[string]string

func (f FieldErrors) Add(field, message string) {
	if _, ok := f[field]; !ok {
		f[field] = message
	}
}

// Err is f as an error, or nil when the form is fine.
func (f FieldErrors) Err() error {
	if len(f) == 0 {
		return nil
	}
	return f
}

func (f FieldErrors) Error() string { return "invalid form" }
