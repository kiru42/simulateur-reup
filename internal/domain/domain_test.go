package domain

import (
	"strings"
	"testing"
)

func TestEmail(t *testing.T) {
	for email, ok := range map[string]bool{
		"ana@example.com": true, "": false, "ana": false, "ana@localhost": false,
		"Ana <ana@example.com>": false, "ana@example.com, bob@example.com": false,
	} {
		if got := EmailMessage(email) == ""; got != ok {
			t.Errorf("EmailMessage(%q) fine = %v, want %v", email, got, ok)
		}
	}
	if got := NormalizeEmail("  Ana@Example.COM "); got != "ana@example.com" {
		t.Errorf("NormalizeEmail = %q", got)
	}
}

func TestPassword(t *testing.T) {
	cases := []struct {
		password, confirmation string
		ok                     bool
	}{
		{"secret12", "secret12", true},
		{"", "", false},
		{"short", "short", false},
		{"secret12", "secret13", false},
		{strings.Repeat("a", 72), strings.Repeat("a", 72), true},
		{strings.Repeat("a", 73), strings.Repeat("a", 73), false},
	}
	for _, c := range cases {
		if got := PasswordMessage(c.password, c.confirmation) == ""; got != c.ok {
			t.Errorf("PasswordMessage(%q, %q) fine = %v, want %v", c.password, c.confirmation, got, c.ok)
		}
	}
}

func TestCleanScenarioName(t *testing.T) {
	if name, message := CleanScenarioName("  Retraite "); name != "Retraite" || message != "" {
		t.Errorf("got %q, %q", name, message)
	}
	// The limit counts characters, not bytes.
	if _, message := CleanScenarioName(strings.Repeat("é", MaxScenarioName)); message != "" {
		t.Errorf("longest name refused: %q", message)
	}
	for _, raw := range []string{"", "   ", strings.Repeat("a", MaxScenarioName+1)} {
		if _, message := CleanScenarioName(raw); message == "" {
			t.Errorf("%q accepted", raw)
		}
	}
}
