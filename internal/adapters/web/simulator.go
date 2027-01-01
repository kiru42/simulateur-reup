package web

import (
	"errors"
	"net/url"

	"github.com/gofiber/fiber/v3"

	"github.com/kiru42/simulateur-reup/internal/domain"
)

// planInput reads the plan of a form or a URL; what's missing takes the
// default value.
func planInput(read func(key string, fallback ...string) string) domain.PlanInput {
	d := domain.DefaultPlan.Input()
	return domain.PlanInput{
		Commitment:   read("commitment", d.Commitment),
		Vintages:     read("vintages", d.Vintages),
		Horizon:      read("horizon", d.Horizon),
		Multiple:     read("multiple", d.Multiple),
		Delay:        read("delay", d.Delay),
		Dividends:    read("dividends", d.Dividends),
		Extra:        read("extra", d.Extra),
		DividendsEnd: read("dividends_end", d.DividendsEnd),
		Payout:       read("payout", d.Payout),
		PayoutStart:  read("payout_start", d.PayoutStart),
		Reserve:      read("reserve", d.Reserve),
	}
}

// planURL is the simulator's page on a plan.
func planURL(in domain.PlanInput) string {
	return "/?" + url.Values{
		"commitment": {in.Commitment}, "vintages": {in.Vintages}, "horizon": {in.Horizon},
		"multiple": {in.Multiple}, "delay": {in.Delay}, "dividends": {in.Dividends}, "extra": {in.Extra}, "dividends_end": {in.DividendsEnd},
		"payout": {in.Payout}, "payout_start": {in.PayoutStart}, "reserve": {in.Reserve},
	}.Encode()
}

// outcome is what a plan gives: a simulation, or what's wrong with it.
type outcome struct {
	Input      domain.PlanInput
	Simulation *domain.Simulation // nil when there are errors
	Errors     domain.FieldErrors
	Save       form // the form that keeps the scenario
}

func (s *Server) simulate(c fiber.Ctx) (outcome, error) {
	o := outcome{Input: planInput(c.Query)}
	simulation, err := s.App.Scenarios.Simulate(o.Input)
	if errors.As(err, &o.Errors) {
		c.Status(fiber.StatusUnprocessableEntity)
		return o, nil
	}
	o.Simulation = simulation
	return o, err
}

// simulator always answers with the whole page: htmx asks for it that way
// when the browser goes back to it.
func (s *Server) simulator(c fiber.Ctx) error {
	o, err := s.simulate(c)
	if err != nil {
		return err
	}
	return render(c, simulatorPage(s.page(c, "Simuler un programme Re-Up"), o))
}

// simulation answers with the results alone, each time the form changes.
func (s *Server) simulation(c fiber.Ctx) error {
	o, err := s.simulate(c)
	if err != nil {
		return err
	}
	if !wantsPart(c) {
		return redirect(c, planURL(o.Input))
	}
	if o.Simulation != nil {
		c.Set("HX-Replace-Url", planURL(o.Input)) // the address can be shared
	}
	return render(c, results(s.page(c, ""), o))
}
