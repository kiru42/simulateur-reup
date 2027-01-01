package app

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/kiru42/simulateur-reup/internal/domain"
)

// AccountService signs users up and in, and looks after their password and
// sessions.
type AccountService struct {
	users     UserStore
	passwords Passwords
	now       func() time.Time
}

// Login checks an email and a password; what's wrong comes back as
// domain.FieldErrors.
func (s *AccountService) Login(ctx context.Context, email, password string) (*domain.User, error) {
	email = domain.NormalizeEmail(email)
	errs := domain.FieldErrors{}
	if msg := domain.EmailMessage(email); msg != "" {
		errs.Add("email", msg)
	}
	if password == "" {
		errs.Add("password", "Saisissez votre mot de passe.")
	}
	if err := errs.Err(); err != nil {
		return nil, err
	}
	user, err := s.users.ByEmail(ctx, email)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}
	// The hash is checked even without a user, so the answer takes as long
	// and doesn't tell which addresses have an account.
	hash := ""
	if user != nil {
		hash = user.Password
	}
	if !s.passwords.Check(hash, password) {
		return nil, domain.FieldErrors{"email": "Aucun compte ne correspond à ces identifiants."}
	}
	return user, nil
}

// Register creates an account; what's wrong comes back as
// domain.FieldErrors.
func (s *AccountService) Register(ctx context.Context, name, email, password, confirmation string) (*domain.User, error) {
	name, email = strings.TrimSpace(name), domain.NormalizeEmail(email)
	errs := domain.FieldErrors{}
	if msg := domain.NameMessage(name); msg != "" {
		errs.Add("name", msg)
	}
	if msg := domain.EmailMessage(email); msg != "" {
		errs.Add("email", msg)
	}
	if msg := domain.PasswordMessage(password, confirmation); msg != "" {
		errs.Add("password", msg)
	}
	if err := errs.Err(); err != nil {
		return nil, err
	}
	hash, err := s.passwords.Hash(password)
	if err != nil {
		return nil, err
	}
	user, err := s.users.Create(ctx, name, email, hash, s.now())
	if errors.Is(err, domain.ErrEmailTaken) {
		return nil, domain.FieldErrors{"email": "Un compte existe déjà avec cette adresse."}
	}
	return user, err
}

// SessionUser returns the user a session names, if the session is still
// valid: one made before the user's last revocation carries an older
// version. nil, nil when it isn't.
func (s *AccountService) SessionUser(ctx context.Context, userID, version int64) (*domain.User, error) {
	user, err := s.users.ByID(ctx, userID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if user.SessionVersion != version {
		return nil, nil
	}
	return user, nil
}

// ChangePassword sets a new password, which signs out every device: it
// returns the session version to keep this one signed in.
func (s *AccountService) ChangePassword(ctx context.Context, user *domain.User, current, password, confirmation string) (int64, error) {
	errs := domain.FieldErrors{}
	if !s.passwords.Check(user.Password, current) {
		errs.Add("current_password", "Ce n'est pas votre mot de passe actuel.")
	}
	if msg := domain.PasswordMessage(password, confirmation); msg != "" {
		errs.Add("password", msg)
	}
	if err := errs.Err(); err != nil {
		return 0, err
	}
	hash, err := s.passwords.Hash(password)
	if err != nil {
		return 0, err
	}
	return s.users.SetPassword(ctx, user.ID, hash, s.now())
}

// RevokeSessions signs out every device; it returns the session version to
// keep this one signed in.
func (s *AccountService) RevokeSessions(ctx context.Context, userID int64) (int64, error) {
	return s.users.RevokeSessions(ctx, userID, s.now())
}
