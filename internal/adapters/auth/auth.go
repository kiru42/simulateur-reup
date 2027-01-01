// Package auth signs the session cookie that identifies the user, hashes
// passwords and guards forms against cross-site requests.
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/kiru42/simulateur-reup/internal/app"
)

const (
	SessionCookie = "session"
	// SessionLifetime is how long a sign-in lasts without "Stay signed in".
	SessionLifetime = 24 * time.Hour
	// RememberLifetime is how long it lasts with it.
	RememberLifetime = 30 * 24 * time.Hour
)

var errInvalid = errors.New("invalid session")

// Signer signs and checks session values with an HMAC key.
type Signer struct{ key []byte }

func NewSigner(secret string) (*Signer, error) {
	key, err := hex.DecodeString(secret)
	if err != nil || len(key) < 32 {
		return nil, errors.New("SESSION_SECRET must be at least 32 bytes, hex-encoded (openssl rand -hex 32)")
	}
	return &Signer{key: key}, nil
}

func (s *Signer) mac(payload string) string {
	h := hmac.New(sha256.New, s.key)
	h.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}

// Session is what a session cookie says: whose it is, its user's session
// version when it was made (bumped to revoke every session), and its end.
type Session struct {
	UserID  int64
	Version int64
	Expires time.Time
}

// Encode returns the cookie value for the session.
func (s *Signer) Encode(sess Session) string {
	payload := strconv.FormatInt(sess.UserID, 10) + "." + strconv.FormatInt(sess.Version, 10) + "." +
		strconv.FormatInt(sess.Expires.Unix(), 10)
	return payload + "." + s.mac(payload)
}

// Decode checks a session cookie value and returns the session it holds.
func (s *Signer) Decode(value string, now time.Time) (Session, error) {
	i := strings.LastIndexByte(value, '.')
	if i < 0 {
		return Session{}, errInvalid
	}
	payload, sig := value[:i], value[i+1:]
	if !hmac.Equal([]byte(sig), []byte(s.mac(payload))) {
		return Session{}, errInvalid
	}
	parts := strings.Split(payload, ".")
	if len(parts) != 3 {
		return Session{}, errInvalid
	}
	var nums [3]int64
	for k, p := range parts {
		n, err := strconv.ParseInt(p, 10, 64)
		if err != nil {
			return Session{}, errInvalid
		}
		nums[k] = n
	}
	sess := Session{UserID: nums[0], Version: nums[1], Expires: time.Unix(nums[2], 0)}
	if now.After(sess.Expires) {
		return Session{}, errInvalid
	}
	return sess, nil
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

// dummyHash keeps a sign-in for an unknown e-mail as slow as a wrong password.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("not a real password"), bcrypt.DefaultCost)

// CheckPassword reports whether password matches hash; an empty hash still
// costs one bcrypt comparison.
func CheckPassword(hash, password string) bool {
	if hash == "" {
		bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// NewToken returns a random URL-safe token, used for the CSRF cookie.
func NewToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// TokensMatch compares two CSRF tokens in constant time.
func TokensMatch(a, b string) bool {
	return a != "" && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// Bcrypt hashes passwords for the app: it implements app.Passwords.
type Bcrypt struct{}

var _ app.Passwords = Bcrypt{}

func (Bcrypt) Hash(password string) (string, error) { return HashPassword(password) }
func (Bcrypt) Check(hash, password string) bool     { return CheckPassword(hash, password) }
