package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/kiru42/simulateur-reup/internal/adapters/sqlite/gen"
	"github.com/kiru42/simulateur-reup/internal/domain"
)

// Users is the users table: it implements app.UserStore.
type Users struct{ DB *sql.DB }

func (r *Users) q() *gen.Queries { return gen.New(r.DB) }

func toUser(row gen.User, err error) (*domain.User, error) {
	if err != nil {
		return nil, notFound(err)
	}
	return &domain.User{ID: row.ID, Name: row.Name, Email: row.Email, Password: row.Password,
		SessionVersion: row.SessionVersion, CreatedAt: time.Unix(row.CreatedAt, 0)}, nil
}

func (r *Users) ByID(ctx context.Context, id int64) (*domain.User, error) {
	return toUser(r.q().UserByID(ctx, id))
}

func (r *Users) ByEmail(ctx context.Context, email string) (*domain.User, error) {
	return toUser(r.q().UserByEmail(ctx, email))
}

func (r *Users) Create(ctx context.Context, name, email, hash string, now time.Time) (*domain.User, error) {
	row, err := r.q().InsertUser(ctx, gen.InsertUserParams{Name: name, Email: email, Password: hash, Now: now.Unix()})
	if isUnique(err) {
		return nil, domain.ErrEmailTaken
	}
	return toUser(row, err)
}

func (r *Users) RevokeSessions(ctx context.Context, id int64, now time.Time) (int64, error) {
	version, err := r.q().RevokeSessions(ctx, gen.RevokeSessionsParams{UpdatedAt: now.Unix(), ID: id})
	return version, notFound(err)
}

func (r *Users) SetPassword(ctx context.Context, id int64, hash string, now time.Time) (int64, error) {
	version, err := r.q().SetPassword(ctx, gen.SetPasswordParams{Password: hash, UpdatedAt: now.Unix(), ID: id})
	return version, notFound(err)
}
