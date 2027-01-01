package app

import (
	"context"
	"errors"
	"time"

	"github.com/kiru42/simulateur-reup/internal/domain"
)

// ScenarioService runs simulations and keeps the ones users name.
type ScenarioService struct {
	scenarios ScenarioStore
	now       func() time.Time
}

// Simulate runs a typed plan; a wrong one comes back as domain.FieldErrors.
func (s *ScenarioService) Simulate(in domain.PlanInput) (*domain.Simulation, error) {
	plan, err := in.Clean()
	if err != nil {
		return nil, err
	}
	return domain.Simulate(plan), nil
}

// ScenarioResult is a scenario and what it gives.
type ScenarioResult struct {
	*domain.Scenario
	Simulation *domain.Simulation
}

// List returns the user's scenarios with their results, the latest first.
func (s *ScenarioService) List(ctx context.Context, userID int64) ([]ScenarioResult, error) {
	scenarios, err := s.scenarios.ForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	results := make([]ScenarioResult, len(scenarios))
	for i, sc := range scenarios {
		results[i] = ScenarioResult{Scenario: sc, Simulation: domain.Simulate(sc.Plan)}
	}
	return results, nil
}

// Create keeps a typed plan under a name; what's wrong comes back as
// domain.FieldErrors.
func (s *ScenarioService) Create(ctx context.Context, userID int64, rawName string, in domain.PlanInput) (*domain.Scenario, error) {
	plan, err := in.Clean()
	errs := domain.FieldErrors{}
	if err != nil && !errors.As(err, &errs) {
		return nil, err
	}
	name, message := domain.CleanScenarioName(rawName)
	if message != "" {
		errs.Add("name", message)
	}
	if err := errs.Err(); err != nil {
		return nil, err
	}
	return s.scenarios.Create(ctx, userID, name, plan, s.now())
}

func (s *ScenarioService) Delete(ctx context.Context, userID, id int64) error {
	return s.scenarios.Delete(ctx, userID, id)
}
