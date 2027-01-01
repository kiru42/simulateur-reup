// Package app holds the use cases: what a user can do, and in which order
// things happen. It works on the domain and talks to the world only through
// the ports of ports.go, which the adapters implement.
package app

import (
	"time"
)

// Deps are the adapters the use cases run on.
type Deps struct {
	Users     UserStore
	Scenarios ScenarioStore
	Passwords Passwords
	Now       func() time.Time // nil: time.Now
}

// App gathers the use cases, one service per subject.
type App struct {
	Accounts  *AccountService
	Scenarios *ScenarioService
}

func New(d Deps) *App {
	if d.Now == nil {
		d.Now = time.Now
	}
	return &App{
		Accounts:  &AccountService{users: d.Users, passwords: d.Passwords, now: d.Now},
		Scenarios: &ScenarioService{scenarios: d.Scenarios, now: d.Now},
	}
}
