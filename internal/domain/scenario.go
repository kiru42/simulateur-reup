package domain

import (
	"strings"
	"time"
	"unicode/utf8"
)

// Scenario is a plan a user kept under a name.
type Scenario struct {
	ID        int64
	UserID    int64
	Name      string
	Plan      Plan
	CreatedAt time.Time
}

// MaxScenarioName is the longest name, in characters.
const MaxScenarioName = 80

// CleanScenarioName trims a typed name; message explains what's wrong with
// it, empty when it's fine.
func CleanScenarioName(raw string) (name, message string) {
	name = strings.TrimSpace(raw)
	switch {
	case name == "":
		return name, "Donnez un nom au scénario."
	case utf8.RuneCountInString(name) > MaxScenarioName:
		return name, "Le nom ne peut pas dépasser 80 caractères."
	}
	return name, ""
}
