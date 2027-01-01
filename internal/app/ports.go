package app

import (
	"context"
	"time"

	"github.com/kiru42/simulateur-reup/internal/domain"
)

// The ports: what the use cases need from the outside, which the adapters
// implement.

type UserStore interface {
	ByID(ctx context.Context, id int64) (*domain.User, error)
	ByEmail(ctx context.Context, email string) (*domain.User, error)
	// Create returns domain.ErrEmailTaken when the address has an account.
	Create(ctx context.Context, name, email, hash string, now time.Time) (*domain.User, error)
	// RevokeSessions and SetPassword sign out every device: they return the
	// session version new sessions must carry.
	RevokeSessions(ctx context.Context, id int64, now time.Time) (int64, error)
	SetPassword(ctx context.Context, id int64, hash string, now time.Time) (int64, error)
}

// ScenarioStore keeps the scenarios. Every method takes the owner: a scenario
// of someone else is domain.ErrNotFound.
type ScenarioStore interface {
	ForUser(ctx context.Context, userID int64) ([]*domain.Scenario, error)
	Create(ctx context.Context, userID int64, name string, plan domain.Plan, now time.Time) (*domain.Scenario, error)
	Delete(ctx context.Context, userID, id int64) error
}

type Passwords interface {
	Hash(password string) (string, error)
	// Check takes as long for an empty hash as for a wrong password.
	Check(hash, password string) bool
}
