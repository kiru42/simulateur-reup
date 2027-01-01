package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/kiru42/simulateur-reup/internal/adapters/sqlite/gen"
	"github.com/kiru42/simulateur-reup/internal/domain"
)

// Scenarios is the scenarios table: it implements app.ScenarioStore.
type Scenarios struct{ DB *sql.DB }

func (r *Scenarios) q() *gen.Queries { return gen.New(r.DB) }

func toScenario(row gen.Scenario) *domain.Scenario {
	return &domain.Scenario{
		ID: row.ID, UserID: row.UserID, Name: row.Name, CreatedAt: time.Unix(row.CreatedAt, 0),
		Plan: domain.Plan{
			Commitment: row.Commitment, Vintages: int(row.Vintages), Horizon: int(row.Horizon),
			Multiple: row.Multiple, Delay: int(row.Delay), Dividends: row.Dividends, Extra: domain.Extra(row.Extra), DividendsEnd: int(row.DividendsEnd),
			Payout: row.Payout, PayoutStart: int(row.PayoutStart), Reserve: row.Reserve,
		},
	}
}

func (r *Scenarios) ForUser(ctx context.Context, userID int64) ([]*domain.Scenario, error) {
	rows, err := r.q().ScenariosForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	list := make([]*domain.Scenario, len(rows))
	for i, row := range rows {
		list[i] = toScenario(row)
	}
	return list, nil
}

func (r *Scenarios) Create(ctx context.Context, userID int64, name string, p domain.Plan, now time.Time) (*domain.Scenario, error) {
	row, err := r.q().InsertScenario(ctx, gen.InsertScenarioParams{
		UserID: userID, Name: name, Commitment: p.Commitment, Vintages: int64(p.Vintages), Horizon: int64(p.Horizon),
		Multiple: p.Multiple, Delay: int64(p.Delay), Dividends: p.Dividends, Extra: int64(p.Extra), DividendsEnd: int64(p.DividendsEnd),
		Payout: p.Payout, PayoutStart: int64(p.PayoutStart), Reserve: p.Reserve, CreatedAt: now.Unix(),
	})
	if err != nil {
		return nil, err
	}
	return toScenario(row), nil
}

func (r *Scenarios) Delete(ctx context.Context, userID, id int64) error {
	return affected(r.q().DeleteScenario(ctx, gen.DeleteScenarioParams{ID: id, UserID: userID}))
}
