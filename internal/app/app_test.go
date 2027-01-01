package app_test

// The use cases, on the real SQLite adapter in a temporary directory. Only
// the password hashing is faked, as bcrypt is slow on purpose.

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/kiru42/simulateur-reup/internal/adapters/sqlite"
	"github.com/kiru42/simulateur-reup/internal/app"
	"github.com/kiru42/simulateur-reup/internal/domain"
)

type plainPasswords struct{}

func (plainPasswords) Hash(p string) (string, error) { return "hash:" + p, nil }
func (plainPasswords) Check(h, p string) bool        { return h == "hash:"+p }

type env struct {
	*app.App
	ctx context.Context
	now time.Time
	ana *domain.User
	bob *domain.User
}

func newEnv(t *testing.T) *env {
	t.Helper()
	conn, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	e := &env{ctx: t.Context(), now: time.Unix(1_800_000_000, 0)}
	e.App = app.New(app.Deps{
		Users: &sqlite.Users{DB: conn}, Scenarios: &sqlite.Scenarios{DB: conn}, Passwords: plainPasswords{},
		Now: func() time.Time { return e.now },
	})
	for name, user := range map[string]**domain.User{"ana": &e.ana, "bob": &e.bob} {
		if *user, err = e.Accounts.Register(e.ctx, name, name+"@example.com", "secret12", "secret12"); err != nil {
			t.Fatal(err)
		}
	}
	return e
}

// wantField checks that err refuses field, and nothing else.
func wantField(t *testing.T, err error, field string) {
	t.Helper()
	var errs domain.FieldErrors
	if !errors.As(err, &errs) || len(errs) != 1 || errs[field] == "" {
		t.Errorf("got %v (%#v), want an error on %q", err, err, field)
	}
}

func TestRegisterAndLogin(t *testing.T) {
	e := newEnv(t)
	_, err := e.Accounts.Register(e.ctx, "Ana", " ANA@example.com", "secret12", "secret12")
	wantField(t, err, "email")

	user, err := e.Accounts.Login(e.ctx, "Ana@Example.com ", "secret12")
	if err != nil || user.ID != e.ana.ID {
		t.Fatalf("login: %+v, %v", user, err)
	}
	// A wrong password and an unknown address get the same answer.
	_, wrong := e.Accounts.Login(e.ctx, "ana@example.com", "nope")
	_, unknown := e.Accounts.Login(e.ctx, "nobody@example.com", "nope")
	wantField(t, wrong, "email")
	wantField(t, unknown, "email")
	var a, b domain.FieldErrors
	if errors.As(wrong, &a) && errors.As(unknown, &b) && a["email"] != b["email"] {
		t.Errorf("the answers differ: %q, %q", a["email"], b["email"])
	}
}

func TestPasswordChangeSignsOut(t *testing.T) {
	e := newEnv(t)
	_, err := e.Accounts.ChangePassword(e.ctx, e.ana, "wrong", "secret34", "secret34")
	wantField(t, err, "current_password")

	version, err := e.Accounts.ChangePassword(e.ctx, e.ana, "secret12", "secret34", "secret34")
	if err != nil {
		t.Fatal(err)
	}
	if user, err := e.Accounts.SessionUser(e.ctx, e.ana.ID, e.ana.SessionVersion); user != nil || err != nil {
		t.Errorf("the old session still works: %+v, %v", user, err)
	}
	if user, err := e.Accounts.SessionUser(e.ctx, e.ana.ID, version); user == nil || err != nil {
		t.Errorf("the new session doesn't work: %v", err)
	}
	if _, err := e.Accounts.Login(e.ctx, "ana@example.com", "secret34"); err != nil {
		t.Errorf("login with the new password: %v", err)
	}
}

func TestScenarios(t *testing.T) {
	e := newEnv(t)
	plan := domain.DefaultPlan.Input()
	_, err := e.Scenarios.Create(e.ctx, e.ana.ID, "  ", plan)
	wantField(t, err, "name")
	wrong := plan
	wrong.Multiple = "9"
	_, err = e.Scenarios.Create(e.ctx, e.ana.ID, "Retraite", wrong)
	wantField(t, err, "multiple")
	_, err = e.Scenarios.Simulate(wrong)
	wantField(t, err, "multiple")

	first, err := e.Scenarios.Create(e.ctx, e.ana.ID, " Retraite ", plan)
	if err != nil {
		t.Fatal(err)
	}
	e.now = e.now.Add(time.Minute)
	late := plan
	late.Multiple, late.Delay, late.Vintages, late.Dividends, late.Extra, late.DividendsEnd = "1,45", "2", "12", "30 000", "2", "9"
	late.Payout, late.PayoutStart = "5 000", "15"
	late.Reserve = "10"
	second, err := e.Scenarios.Create(e.ctx, e.ana.ID, "Prudent", late)
	if err != nil {
		t.Fatal(err)
	}
	list, err := e.Scenarios.List(e.ctx, e.ana.ID)
	if err != nil || len(list) != 2 || list[0].ID != second.ID || list[1].ID != first.ID {
		t.Fatalf("list: %+v, %v; want the latest first", list, err)
	}
	want := domain.Plan{Commitment: 100_000, Vintages: 12, Horizon: 20, Multiple: 145, Delay: 2, Dividends: 30_000, Extra: domain.ExtraMax, DividendsEnd: 9, Payout: 5_000, PayoutStart: 15, Reserve: 10}
	if list[0].Plan != want || list[1].Name != "Retraite" || list[1].Simulation.SelfFunded != 7 {
		t.Errorf("kept as %+v and %+v", list[0].Scenario, list[1].Scenario)
	}
	if err := e.Scenarios.Delete(e.ctx, e.ana.ID, first.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := e.Scenarios.List(e.ctx, e.ana.ID); len(list) != 1 {
		t.Errorf("%d scenarios after the deletion, want 1", len(list))
	}
}

// Someone else's scenario doesn't exist.
func TestScenariosBelongToTheirUser(t *testing.T) {
	e := newEnv(t)
	sc, err := e.Scenarios.Create(e.ctx, e.ana.ID, "Privé", domain.DefaultPlan.Input())
	if err != nil {
		t.Fatal(err)
	}
	if list, err := e.Scenarios.List(e.ctx, e.bob.ID); err != nil || len(list) != 0 {
		t.Errorf("bob sees %d scenarios, %v", len(list), err)
	}
	if err := e.Scenarios.Delete(e.ctx, e.bob.ID, sc.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("delete: %v, want ErrNotFound", err)
	}
	if list, _ := e.Scenarios.List(e.ctx, e.ana.ID); len(list) != 1 {
		t.Error("ana's scenario is gone")
	}
}
