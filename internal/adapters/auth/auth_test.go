package auth

import (
	"strings"
	"testing"
	"time"
)

func TestSession(t *testing.T) {
	s, err := NewSigner(strings.Repeat("ab", 32))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_800_000_000, 0)
	want := Session{UserID: 7, Version: 3, Expires: now.Add(time.Hour)}
	value := s.Encode(want)
	if got, err := s.Decode(value, now); err != nil || got != want {
		t.Errorf("got %+v, %v", got, err)
	}
	if _, err := s.Decode(value, now.Add(2*time.Hour)); err == nil {
		t.Error("an expired session was accepted")
	}
	other, _ := NewSigner(strings.Repeat("cd", 32))
	for name, bad := range map[string]string{
		"empty": "", "no signature": "7.3.1800003600", "another user": "8" + value[1:], "another key": other.Encode(want),
	} {
		if _, err := s.Decode(bad, now); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestNewSignerRefusesWeakSecrets(t *testing.T) {
	for _, secret := range []string{"", "not hex", strings.Repeat("ab", 31)} {
		if _, err := NewSigner(secret); err == nil {
			t.Errorf("%q was accepted", secret)
		}
	}
}

func TestPasswords(t *testing.T) {
	hash, err := Bcrypt{}.Hash("secret12")
	if err != nil {
		t.Fatal(err)
	}
	if !(Bcrypt{}).Check(hash, "secret12") || (Bcrypt{}).Check(hash, "secret13") || (Bcrypt{}).Check("", "secret12") {
		t.Error("wrong answer from Check")
	}
}
