package web

import (
	"net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/kiru42/simulateur-reup/internal/adapters/auth"
	"github.com/kiru42/simulateur-reup/internal/domain"
)

const (
	csrfCookie  = "csrf"
	csrfHeader  = "X-CSRF-Token"
	flashCookie = "flash"
)

// logRequest writes one line per request. It never logs a query string or a
// body: they may hold personal data.
func (s *Server) logRequest(c fiber.Ctx) error {
	start, method, path := time.Now(), c.Method(), c.Path()
	err := c.Next()
	status := c.Response().StatusCode()
	if err != nil {
		status = statusOf(err) // what handleError will answer
	}
	s.Log.Info("request", "method", method, "path", path, "status", status, "ms", time.Since(start).Milliseconds())
	return err
}

// csrf is a double-submit check: the page carries the token of the csrf
// cookie, and htmx sends it back in a header (hx-headers on <body>). A site
// that can't read the cookie can't forge the header. Unlike a token kept in
// server memory, it survives restarts.
func (s *Server) csrf(c fiber.Ctx) error {
	token := c.Cookies(csrfCookie)
	if token == "" {
		token = auth.NewToken()
		s.setCookie(c, csrfCookie, token, time.Time{})
	}
	c.Locals("csrf", token)

	switch c.Method() {
	case fiber.MethodGet, fiber.MethodHead, fiber.MethodOptions:
		return c.Next()
	}
	sent := c.Get(csrfHeader)
	if sent == "" && strings.HasPrefix(c.Get(fiber.HeaderContentType), fiber.MIMEApplicationForm) {
		sent = c.FormValue("_csrf") // a form posted without JavaScript
	}
	if !auth.TokensMatch(sent, c.Cookies(csrfCookie)) {
		return fiber.ErrForbidden
	}
	return c.Next()
}

// setCookie writes a cookie scripts can't read; it lasts until expires, or as
// long as the browser when that's zero.
func (s *Server) setCookie(c fiber.Ctx, name, value string, expires time.Time) {
	c.Cookie(&fiber.Cookie{
		Name: name, Value: value, Path: "/", Expires: expires,
		HTTPOnly: true, Secure: s.Secure, SameSite: fiber.CookieSameSiteLaxMode,
	})
}

// loadUser reads the session cookie and puts the signed-in user in Locals.
func (s *Server) loadUser(c fiber.Ctx) error {
	value := c.Cookies(auth.SessionCookie)
	if value == "" {
		return c.Next()
	}
	if sess, err := s.Signer.Decode(value, time.Now()); err == nil {
		user, err := s.App.Accounts.SessionUser(c.Context(), sess.UserID, sess.Version)
		if err != nil {
			return err
		}
		if user != nil {
			c.Locals("user", user)
			c.Locals("session", sess)
			return c.Next()
		}
	}
	c.ClearCookie(auth.SessionCookie)
	return c.Next()
}

// currentUser is the signed-in user; never nil behind requireUser.
func currentUser(c fiber.Ctx) *domain.User {
	user, _ := c.Locals("user").(*domain.User)
	return user
}

func (s *Server) requireUser(c fiber.Ctx) error {
	if currentUser(c) == nil {
		return redirect(c, "/login")
	}
	return c.Next()
}

func (s *Server) guestOnly(c fiber.Ctx) error {
	if currentUser(c) != nil {
		return redirect(c, home)
	}
	return c.Next()
}

func (s *Server) signIn(c fiber.Ctx, user *domain.User, remember bool) {
	lifetime := auth.SessionLifetime
	if remember {
		lifetime = auth.RememberLifetime
	}
	s.setSession(c, auth.Session{UserID: user.ID, Version: user.SessionVersion, Expires: time.Now().Add(lifetime)}, remember)
}

// setSession writes the session cookie; a remembered one outlives the browser.
func (s *Server) setSession(c fiber.Ctx, sess auth.Session, remember bool) {
	var expires time.Time
	if remember {
		expires = sess.Expires
	}
	s.setCookie(c, auth.SessionCookie, s.Signer.Encode(sess), expires)
}

// renewSession keeps the current device signed in after the user's sessions
// were revoked, with the new version and the same end.
func (s *Server) renewSession(c fiber.Ctx, version int64) {
	sess, _ := c.Locals("session").(auth.Session)
	sess.Version = version
	s.setSession(c, sess, time.Until(sess.Expires) > auth.SessionLifetime)
}

func isHTMX(c fiber.Ctx) bool { return c.Get("HX-Request") == "true" }

// wantsPart reports whether htmx asks for a part of a page. A boosted link or
// form is an htmx request too, but it wants the whole page.
func wantsPart(c fiber.Ctx) bool { return isHTMX(c) && c.Get("HX-Boosted") != "true" }

// redirect sends htmx to url with a full page load (HX-Redirect), and a
// plain request with a 303.
func redirect(c fiber.Ctx, url string) error {
	if isHTMX(c) {
		c.Set("HX-Redirect", url)
		return c.SendStatus(fiber.StatusNoContent)
	}
	return c.Redirect().Status(fiber.StatusSeeOther).To(url)
}

// flash keeps a message for the next page shown.
func (s *Server) flash(c fiber.Ctx, message string) {
	s.setCookie(c, flashCookie, url.QueryEscape(message), time.Time{})
}

func takeFlash(c fiber.Ctx) string {
	raw := c.Cookies(flashCookie)
	if raw == "" {
		return ""
	}
	c.ClearCookie(flashCookie)
	message, _ := url.QueryUnescape(raw)
	return message
}
