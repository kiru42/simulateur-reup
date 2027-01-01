package web

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	"github.com/kiru42/simulateur-reup/internal/domain"
)

func (s *Server) scenarioIndex(c fiber.Ctx) error {
	list, err := s.App.Scenarios.List(c.Context(), currentUser(c).ID)
	if err != nil {
		return err
	}
	return render(c, scenariosPage(s.page(c, "Mes scénarios"), list))
}

func (s *Server) scenarioCreate(c fiber.Ctx) error {
	in, name := planInput(c.FormValue), c.FormValue("name")
	_, err := s.App.Scenarios.Create(c.Context(), currentUser(c).ID, name, in)
	var errs domain.FieldErrors
	if errors.As(err, &errs) {
		c.Status(fiber.StatusUnprocessableEntity)
		f := form{Old: map[string]string{"name": name}, Errors: errs}
		if wantsPart(c) {
			return render(c, saveForm(csrfToken(c), in, f))
		}
		// The form was sent without JavaScript: show the whole page again.
		o := outcome{Input: in, Save: f}
		if o.Simulation, err = s.App.Scenarios.Simulate(in); err != nil {
			o.Errors = errs
		}
		return render(c, simulatorPage(s.page(c, "Simuler un programme Re-Up"), o))
	}
	if err != nil {
		return err
	}
	s.flash(c, "Scénario enregistré.")
	return redirect(c, "/scenarios")
}

func (s *Server) scenarioDelete(c fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil {
		return err
	}
	if err := s.App.Scenarios.Delete(c.Context(), currentUser(c).ID, id); err != nil {
		return err
	}
	list, err := s.App.Scenarios.List(c.Context(), currentUser(c).ID)
	if err != nil {
		return err
	}
	return render(c, scenarioList(list))
}
