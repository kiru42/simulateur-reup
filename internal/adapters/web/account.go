package web

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/kiru42/simulateur-reup/internal/adapters/auth"
	"github.com/kiru42/simulateur-reup/internal/domain"
)

// form is what a refused form shows again: Old keeps what was typed (never a
// password), Errors maps a field to its message.
type form struct {
	Old    map[string]string
	Errors domain.FieldErrors
}

func (s *Server) loginForm(c fiber.Ctx) error {
	return render(c, loginPage(s.page(c, "Se connecter"), form{}))
}

func (s *Server) login(c fiber.Ctx) error {
	email := c.FormValue("email")
	user, err := s.App.Accounts.Login(c.Context(), email, c.FormValue("password"))
	var errs domain.FieldErrors
	if errors.As(err, &errs) {
		return render(c.Status(fiber.StatusUnprocessableEntity), loginPage(s.page(c, "Se connecter"),
			form{Old: map[string]string{"email": domain.NormalizeEmail(email)}, Errors: errs}))
	}
	if err != nil {
		return err
	}
	s.signIn(c, user, c.FormValue("remember") != "")
	return redirect(c, home)
}

func (s *Server) registerForm(c fiber.Ctx) error {
	return render(c, registerPage(s.page(c, "Créer un compte"), form{}))
}

func (s *Server) register(c fiber.Ctx) error {
	name, email := c.FormValue("name"), c.FormValue("email")
	user, err := s.App.Accounts.Register(c.Context(), name, email, c.FormValue("password"), c.FormValue("password_confirmation"))
	var errs domain.FieldErrors
	if errors.As(err, &errs) {
		return render(c.Status(fiber.StatusUnprocessableEntity), registerPage(s.page(c, "Créer un compte"), form{
			Old:    map[string]string{"name": strings.TrimSpace(name), "email": domain.NormalizeEmail(email)},
			Errors: errs,
		}))
	}
	if err != nil {
		return err
	}
	s.signIn(c, user, false)
	return redirect(c, home)
}

func (s *Server) logout(c fiber.Ctx) error {
	c.ClearCookie(auth.SessionCookie)
	return redirect(c, "/login")
}

func (s *Server) account(c fiber.Ctx) error {
	return render(c, accountPage(s.page(c, "Mon compte"), form{}))
}

// accountPassword changes the password, which signs out every other device.
func (s *Server) accountPassword(c fiber.Ctx) error {
	version, err := s.App.Accounts.ChangePassword(c.Context(), currentUser(c),
		c.FormValue("current_password"), c.FormValue("password"), c.FormValue("password_confirmation"))
	var errs domain.FieldErrors
	if errors.As(err, &errs) {
		return render(c.Status(fiber.StatusUnprocessableEntity), accountPage(s.page(c, "Mon compte"), form{Errors: errs}))
	}
	if err != nil {
		return err
	}
	s.renewSession(c, version)
	s.flash(c, "Mot de passe changé. Vos autres appareils ont été déconnectés.")
	return redirect(c, "/account")
}

// accountRevokeSessions signs out every device but this one.
func (s *Server) accountRevokeSessions(c fiber.Ctx) error {
	version, err := s.App.Accounts.RevokeSessions(c.Context(), currentUser(c).ID)
	if err != nil {
		return err
	}
	s.renewSession(c, version)
	s.flash(c, "Vos autres appareils ont été déconnectés.")
	return redirect(c, "/account")
}
