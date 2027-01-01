// Package web is the HTTP adapter: Fiber handlers that read requests, call
// the app's use cases and render templ views, with htmx for the partial
// updates. No business rule lives here. The views are the *.templ files;
// templ turns them into the *_templ.go ones.
package web

//go:generate go tool templ generate

import (
	"context"
	"embed"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/static"

	"github.com/kiru42/simulateur-reup/internal/adapters/auth"
	"github.com/kiru42/simulateur-reup/internal/app"
	"github.com/kiru42/simulateur-reup/internal/domain"
)

//go:embed static
var staticFS embed.FS

// home is where signed-in users land.
const home = "/"

// contentSecurityPolicy allows this site's own files only: no inline script
// or style, no CDN. Loosen it here if a page really needs it.
const contentSecurityPolicy = "default-src 'self'; img-src 'self' data:; object-src 'none'; " +
	"base-uri 'self'; form-action 'self'; frame-ancestors 'none'"

type Server struct {
	App        *app.App
	Signer     *auth.Signer
	Log        *slog.Logger
	AppName    string
	Secure     bool                        // cookies only over HTTPS, and HSTS
	TrustProxy bool                        // the client's IP comes from X-Forwarded-For
	Ready      func(context.Context) error // nil when the app can serve
}

// Fiber returns the site, its routes and middlewares.
func (s *Server) Fiber() *fiber.App {
	config := fiber.Config{
		AppName:      s.AppName,
		BodyLimit:    1 << 20,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  75 * time.Second,
		ErrorHandler: s.handleError,
	}
	if s.TrustProxy {
		// Only a proxy on this machine or a private network is believed.
		config.TrustProxy = true
		config.TrustProxyConfig = fiber.TrustProxyConfig{Loopback: true, Private: true}
		config.ProxyHeader = fiber.HeaderXForwardedFor
		config.EnableIPValidation = true
	}
	f := fiber.New(config)

	f.Get("/healthz", s.health)

	security := helmet.Config{
		ContentSecurityPolicy:     contentSecurityPolicy,
		XFrameOptions:             "DENY",
		ReferrerPolicy:            "same-origin",
		CrossOriginEmbedderPolicy: "unsafe-none",
	}
	if s.Secure {
		security.HSTSMaxAge = 365 * 24 * 3600
		security.HSTSExcludeSubdomains = true
	}
	f.Use(s.logRequest, recover.New(), helmet.New(security))
	f.Get("/static*", static.New("static", static.Config{FS: staticFS, MaxAge: 3600}))
	f.Use(s.csrf, s.loadUser)

	// The guards go on each route: a Group with a handler would run it for
	// every path under its prefix, and "" is all of them.
	f.Get("/login", s.guestOnly, s.loginForm)
	f.Post("/login", s.limit(), s.guestOnly, s.login)
	f.Get("/register", s.guestOnly, s.registerForm)
	f.Post("/register", s.limit(), s.guestOnly, s.register)
	f.Post("/logout", s.logout)

	f.Get("/", s.simulator) // public: only keeping a scenario takes an account
	f.Get("/simulation", s.simulation)
	f.Get("/scenarios", s.requireUser, s.scenarioIndex)
	f.Post("/scenarios", s.requireUser, s.scenarioCreate)
	f.Delete("/scenarios/:id", s.requireUser, s.scenarioDelete)

	f.Get("/account", s.requireUser, s.account)
	f.Post("/account/password", s.limit(), s.requireUser, s.accountPassword)
	f.Post("/account/sessions", s.requireUser, s.accountRevokeSessions)

	f.Use(func(fiber.Ctx) error { return fiber.ErrNotFound })
	return f
}

// limit allows ten attempts a minute per client to a route that checks a
// password. It counts in this process's memory.
func (s *Server) limit() fiber.Handler {
	return limiter.New(limiter.Config{
		Max: 10, Expiration: time.Minute,
		LimitReached: func(fiber.Ctx) error { return fiber.ErrTooManyRequests },
	})
}

// health answers load balancers and uptime checks.
func (s *Server) health(c fiber.Ctx) error {
	if s.Ready != nil {
		if err := s.Ready(c.Context()); err != nil {
			s.Log.Error("not ready", "err", err)
			return c.Status(fiber.StatusServiceUnavailable).SendString("unavailable")
		}
	}
	return c.SendString("ok")
}

// paramID reads the route's :id; domain.ErrNotFound if it isn't one.
func paramID(c fiber.Ctx) (int64, error) {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return 0, domain.ErrNotFound
	}
	return id, nil
}

// statusOf is the HTTP status that answers err.
func statusOf(err error) int {
	var fe *fiber.Error
	var fields domain.FieldErrors
	switch {
	case errors.As(err, &fe):
		return fe.Code
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound
	case errors.As(err, &fields):
		return http.StatusUnprocessableEntity
	}
	return http.StatusInternalServerError
}

// handleError renders errors as a page, or as a toast for htmx requests. The
// details stay in the log.
func (s *Server) handleError(c fiber.Ctx, err error) error {
	code := statusOf(err)
	if code >= 500 {
		s.Log.Error("request failed", "method", c.Method(), "path", c.Path(), "err", err)
	}
	message := map[int]string{
		http.StatusNotFound:              "Cette page n'existe pas.",
		http.StatusForbidden:             "Action refusée. Rechargez la page et réessayez.",
		http.StatusRequestEntityTooLarge: "L'envoi est trop volumineux.",
		http.StatusTooManyRequests:       "Trop de tentatives. Réessayez dans une minute.",
	}[code]
	if message == "" {
		message = "Une erreur est survenue. Réessayez dans un instant."
	}
	if isHTMX(c) {
		// app.js shows the text of an htmx error response as a toast.
		return c.Status(code).SendString(message)
	}
	return render(c.Status(code), errorPage(s.page(c, "Erreur"), code, message))
}
