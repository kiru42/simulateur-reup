package domain

import (
	"errors"
	"math"
	"testing"
)

// The reference: the net flows, in k€, of the illustration on
// https://www.altaroc.pe/private-equity/re-up (100 k€ a year for 20 years).
func TestSimulateMatchesAltaroc(t *testing.T) {
	s := Simulate(DefaultPlan)
	want := []int64{-20, -40, -60, -70, -80, -40, 0, 25, 50, 70, 70, 70, 70, 70, 70, 70, 70, 70, 70, 70}
	for i, y := range s.Years {
		if got := y.Surplus - y.Pocket; got != want[i]*100_000 {
			t.Errorf("year %d: net %d cents, want %d k€", y.Number, got, want[i])
		}
	}
	if s.MaxEffort != 310*100_000 {
		t.Errorf("MaxEffort = %d cents, want 310 k€", s.MaxEffort)
	}
	if s.SelfFunded != 7 {
		t.Errorf("SelfFunded = %d, want 7", s.SelfFunded)
	}
	// -310 + 0 + 25 + 50 + 70 x 4 = 45: the 13th year is the first above zero.
	if s.Breakeven != 13 {
		t.Errorf("Breakeven = %d, want 13", s.Breakeven)
	}
}

// One vintage: 80 k€ paid for 100 k€ committed, got back in year 7, 1.7x.
func TestSimulateOneVintage(t *testing.T) {
	p := DefaultPlan
	p.Vintages, p.Horizon = 1, 12
	s := Simulate(p)
	if s.MaxEffort != 80*100_000 || s.Breakeven != 7 {
		t.Errorf("effort %d, breakeven %d; want 80 k€ and year 7", s.MaxEffort, s.Breakeven)
	}
	if s.SelfFunded != 0 {
		t.Errorf("SelfFunded = %d, want none: the last call is partly paid", s.SelfFunded)
	}
	if last := s.Last(); last.Balance != 70*100_000 || last.Value != 0 {
		t.Errorf("the vintage ends with %+v, want a gain of 70 k€ and no value left", last)
	}
	// The value at the end of year 1 is the call just paid.
	if s.Years[0].Value != 20*100_000 {
		t.Errorf("value in year 1: %d", s.Years[0].Value)
	}
}

// Whatever the plan, no money appears or vanishes.
func TestSimulateBalances(t *testing.T) {
	for _, commitment := range []int64{MinCommitment, 33_333, MaxCommitment} {
		for _, multiple := range []int64{MinMultiple, 100, 137, MaxMultiple} {
			for delay := range MaxDelay + 1 {
				p := Plan{Commitment: commitment, Vintages: 7, Horizon: 30, Multiple: multiple, Delay: delay}
				s := Simulate(p)
				var calls, distributions int64
				for _, y := range s.Years {
					calls += y.Call
					distributions += y.Distribution
					if y.Call != y.Pocket+y.Reinvested || y.Distribution != y.Surplus+y.Reinvested || y.Pocket < 0 || y.Surplus < 0 || y.Value < 0 {
						t.Fatalf("%+v: year %+v", p, y)
					}
				}
				if want := 7 * commitment * 100; calls != want {
					t.Errorf("%+v: calls %d, want %d", p, calls, want)
				}
				if want := 7 * commitment * multiple; distributions != want {
					t.Errorf("%+v: distributions %d, want %d", p, distributions, want)
				}
				if last := s.Last(); last.Balance != distributions-calls || last.Value != 0 {
					t.Errorf("%+v: ends with %+v", p, last)
				}
				if gain := multiple - 100; gain > 0 && s.Rate <= 0 || gain < 0 && s.Rate >= 0 {
					t.Errorf("%+v: rate %f", p, s.Rate)
				}
			}
		}
	}
}

// 50 k€ of dividends a year against the reference flows: the treasury is at
// 30, 40, 30, 10, -20, -10, 40 k€... It starts empty.
func TestSimulateHoldingCash(t *testing.T) {
	s := Simulate(DefaultPlan)
	for i, want := range []int64{30, 40, 30, 10, -20, -10, 40, 115, 215, 335} {
		if got := s.Years[i].Cash; got != want*100_000 {
			t.Errorf("year %d: cash %d cents, want %d k€", i+1, got, want)
		}
	}
	if s.Shortfall != 20*100_000 || s.ShortfallYear != 5 {
		t.Errorf("shortfall %d in year %d, want 20 k€ in year 5", s.Shortfall, s.ShortfallYear)
	}
	if last := s.Last(); last.Cash != (535+20*50)*100_000 {
		t.Errorf("final cash %d, want 1 535 k€", last.Cash)
	}

	none, rich := DefaultPlan, DefaultPlan
	none.Dividends, rich.Dividends = 0, 60_000
	if s := Simulate(none); s.Shortfall != s.MaxEffort || s.Last().Cash != s.Last().Balance {
		t.Errorf("without dividends: shortfall %d, cash %d", s.Shortfall, s.Last().Cash)
	}
	if s := Simulate(rich); s.Shortfall != 0 || s.ShortfallYear != 0 {
		t.Errorf("60 k€ a year: shortfall %d in year %d, want none", s.Shortfall, s.ShortfallYear)
	}
}

// The treasury is short in years 5 and 6, so the second commitments start in
// year 7. Fourteen of them add their own programme: 115 k€ of balance after 14
// years, and as many shares as the first one.
func TestSimulateSecondVintage(t *testing.T) {
	p := DefaultPlan
	p.Extra = ExtraOne
	s := Simulate(p)
	for _, y := range s.Years {
		want := 1
		if y.Number >= 7 {
			want = 2
		}
		if y.Commitments != want {
			t.Errorf("year %d: %d commitments, want %d", y.Number, y.Commitments, want)
		}
	}
	if s.Extras != 14 || s.FirstExtra != 7 {
		t.Errorf("doubled %d times from year %d, want 14 from year 7", s.Extras, s.FirstExtra)
	}
	if got := s.Last().Cash - s.Single.Last().Cash; got != 115*100_000 {
		t.Errorf("the second commitments add %d cents, want 115 k€", got)
	}
	if s.Last().Value != 2*s.Single.Last().Value {
		t.Errorf("value %d, want twice %d", s.Last().Value, s.Single.Last().Value)
	}
	if s.Shortfall != s.Single.Shortfall {
		t.Errorf("the second commitments change the shortfall: %d, was %d", s.Shortfall, s.Single.Shortfall)
	}

	p.Dividends = 0
	if s := Simulate(p); s.FirstExtra != 0 && s.Years[s.FirstExtra-1].Cash < 0 {
		t.Errorf("doubled in year %d without the cash", s.FirstExtra)
	}
}

// Whatever the plan, the extra vintages never create nor deepen a shortfall,
// even after the horizon; and with the maximum, one more always would.
func TestExtraVintagesAreAffordable(t *testing.T) {
	taken := map[Extra]int{}
	for _, dividends := range []int64{0, 10_000, 50_000, 90_000, 500_000} {
		for _, multiple := range []int64{MinMultiple, 100, 137, 170, MaxMultiple} {
			for delay := range MaxDelay + 1 {
				for _, extra := range []Extra{ExtraOne, ExtraMax} {
					// Past the last of these calls and distributions.
					p := Plan{Commitment: 100_000, Vintages: 12, Horizon: 30, Multiple: multiple, Delay: delay, Dividends: dividends, Extra: extra}
					s := Simulate(p)
					taken[extra] += s.Extras
					for i, y := range s.Years {
						if y.Cash < 0 && y.Cash < s.Single.Years[i].Cash {
							t.Errorf("%+v: year %d at %d, was %d", p, y.Number, y.Cash, s.Single.Years[i].Cash)
						}
					}
					if s.CallsLeft != 0 {
						t.Errorf("%+v: %d left to call", p, s.CallsLeft)
					}
					if extra == ExtraMax && roomForOneMore(s) {
						t.Errorf("%+v: room for one more in the last year", p)
					}
				}
			}
		}
	}
	if taken[ExtraOne] == 0 || taken[ExtraMax] <= taken[ExtraOne] {
		t.Errorf("extras taken: %v", taken)
	}
}

// roomForOneMore tries one more vintage in the last subscription year.
func roomForOneMore(s *Simulation) bool {
	calls, distributions := vintageFlows(s.Plan)
	var net int64
	for age, y := range s.Years[s.Plan.Vintages-1:] {
		if age < len(calls) {
			net += distributions[age] - calls[age]
		}
		if y.Cash+net < 0 {
			return false
		}
	}
	return true
}

// The illustration's flows with 50 k€ of dividends. The commitments leave next
// to no margin, so distributions a year late would cost far more than the
// 20 k€ of the plan.
func TestMaximumVintages(t *testing.T) {
	p := DefaultPlan
	p.Extra = ExtraMax
	s := Simulate(p)
	want := []int{1, 1, 1, 1, 1, 1, 3, 2, 3, 3, 2, 6, 5, 5, 8, 3, 12, 13, 5, 18}
	for i, y := range s.Years {
		if y.Commitments != want[i] {
			t.Errorf("year %d: %d commitments, want %d", y.Number, y.Commitments, want[i])
		}
	}
	if s.Shortfall != 20*100_000 || s.LateShortfall != 970*100_000 || s.LateYear != 20 {
		t.Errorf("shortfall %d; late %d in year %d", s.Shortfall, s.LateShortfall, s.LateYear)
	}
}

// 140 k€ a year. The treasury is at 335 k€ in year 10, then gains 120 k€ a
// year: from year 10 the eleven payouts end at -5 k€, from year 11 the ten of
// them leave 1 535 - 1 400 = 135 k€.
func TestPayout(t *testing.T) {
	p := DefaultPlan
	p.Payout = 140_000
	s := Simulate(p)
	if s.PayoutFrom != 11 || !s.PayoutKept || s.TotalPayout != 1_400*100_000 || s.Last().Cash != 135*100_000 {
		t.Errorf("from year %d (kept: %v), %d in all, %d left", s.PayoutFrom, s.PayoutKept, s.TotalPayout, s.Last().Cash)
	}
	if s.Years[9].Payout != 0 || s.Years[10].Payout != 140*100_000 {
		t.Errorf("payouts of years 10 and 11: %d, %d", s.Years[9].Payout, s.Years[10].Payout)
	}

	p.PayoutStart = 10 // one year too early
	if s := Simulate(p); s.PayoutFrom != 10 || s.PayoutKept || s.Last().Cash != -5*100_000 {
		t.Errorf("from year 10: %d, kept: %v, %d left", s.PayoutFrom, s.PayoutKept, s.Last().Cash)
	}
	p.PayoutStart, p.Payout = 0, MaxDividends
	if s := Simulate(p); s.PayoutFrom != 0 || s.PayoutKept || s.TotalPayout != 0 {
		t.Errorf("a payout too large starts in year %d", s.PayoutFrom)
	}
}

// Payouts come before the extra vintages, which never endanger them.
func TestPayoutComesBeforeExtras(t *testing.T) {
	for _, extra := range []Extra{ExtraOne, ExtraMax} {
		for _, start := range []int{0, 12, 16} {
			p := DefaultPlan
			p.Payout, p.PayoutStart, p.Extra = 140_000, start, extra
			s := Simulate(p)
			if !s.PayoutKept || s.PayoutFrom != s.Single.PayoutFrom || s.Extras == 0 {
				t.Errorf("extra %d, start %d: from year %d (kept: %v), %d extras", extra, start, s.PayoutFrom, s.PayoutKept, s.Extras)
			}
			p.Payout = 0
			if free := Simulate(p); free.Extras < s.Extras {
				t.Errorf("extra %d, start %d: %d extras with payouts, %d without", extra, start, s.Extras, free.Extras)
			}
		}
	}
}

// With a reserve, every year from the first extra vintage or the earliest
// payout keeps at least that share of the holding in cash, and a larger
// reserve ends with less in shares. (It may well take more vintages: later ones.)
func TestReserve(t *testing.T) {
	for _, payout := range []int64{0, 60_000} {
		before := int64(math.MaxInt64)
		for _, reserve := range []int64{0, 5, 10, 20, 30, 50} {
			p := DefaultPlan
			p.Extra, p.Reserve, p.Payout = ExtraMax, reserve, payout
			s := Simulate(p)
			for _, y := range s.Years {
				started := s.FirstExtra > 0 && y.Number >= s.FirstExtra || s.PayoutFrom > 0 && y.Number >= s.PayoutFrom
				if started && (100-reserve)*y.Cash < reserve*y.Value {
					t.Errorf("reserve %d%%, payout %d, year %d: cash %d, shares %d", reserve, payout, y.Number, y.Cash, y.Value)
				}
			}
			if s.Extras == 0 || s.Last().Value >= before {
				t.Errorf("reserve %d%%, payout %d: %d extras, %d in shares, %d with a smaller one", reserve, payout, s.Extras, s.Last().Value, before)
			}
			before = s.Last().Value
		}
	}
	// A reserve changes nothing to the yearly vintages.
	p := DefaultPlan
	p.Reserve = 30
	if s := Simulate(p); s.Extras != 0 || s.Last().Cash != Simulate(DefaultPlan).Last().Cash {
		t.Errorf("the reserve changed the plan: %d extras, cash %d", s.Extras, s.Last().Cash)
	}
}

func TestDividendsEnd(t *testing.T) {
	p := DefaultPlan
	p.DividendsEnd = 3
	s := Simulate(p)
	// 150 k€ received in all; the programme is 310 k€ down in years 6 and 7.
	if s.Years[2].Dividend != 50*100_000 || s.Years[3].Dividend != 0 {
		t.Errorf("dividends of years 3 and 4: %d, %d", s.Years[2].Dividend, s.Years[3].Dividend)
	}
	if s.Shortfall != 160*100_000 || s.ShortfallYear != 6 || s.Last().Cash != (535+150)*100_000 {
		t.Errorf("shortfall %d in year %d, final cash %d", s.Shortfall, s.ShortfallYear, s.Last().Cash)
	}

	// The projection knows the end: fewer extra vintages, and never more debt.
	p.DividendsEnd, p.Extra, p.Vintages, p.Horizon = 10, ExtraMax, 20, 35
	stopped := Simulate(p)
	p.DividendsEnd = 0
	if endless := Simulate(p); stopped.Extras == 0 || stopped.Extras >= endless.Extras {
		t.Errorf("%d extras when dividends stop, %d otherwise", stopped.Extras, endless.Extras)
	}
	for _, y := range stopped.Years[6:] {
		if y.Cash < 0 {
			t.Errorf("year %d: cash %d", y.Number, y.Cash)
		}
	}
}

// The largest plan stays far from the limits of int64.
func TestExtraVintagesDoNotOverflow(t *testing.T) {
	s := Simulate(Plan{Commitment: MinCommitment, Vintages: MaxHorizon, Horizon: MaxHorizon, Multiple: MaxMultiple, Dividends: MaxDividends, Extra: ExtraMax})
	for _, y := range s.Years {
		if y.Commitments < 1 || y.Cash < 0 || y.Call < 0 || y.Distribution < 0 || y.Value < 0 || y.Value > 1e18 {
			t.Fatalf("year %+v", y)
		}
	}
}

func TestCallsLeft(t *testing.T) {
	// The last four vintages have 80, 60, 40 and 20 k€ still to be called.
	if s := Simulate(DefaultPlan); s.CallsLeft != 200*100_000 {
		t.Errorf("CallsLeft = %d, want 200 k€", s.CallsLeft)
	}
}

func TestDelayCostsMore(t *testing.T) {
	late := DefaultPlan
	late.Delay = 2
	a, b := Simulate(DefaultPlan), Simulate(late)
	if b.MaxEffort <= a.MaxEffort || b.SelfFunded != a.SelfFunded+2 || b.Rate >= a.Rate {
		t.Errorf("late: effort %d, self-funded %d, rate %f", b.MaxEffort, b.SelfFunded, b.Rate)
	}
}

func TestCleanPlan(t *testing.T) {
	if p, err := DefaultPlan.Input().Clean(); err != nil || p != DefaultPlan {
		t.Errorf("the default plan comes back as %+v, %v", p, err)
	}
	second := DefaultPlan
	second.Extra, second.DividendsEnd, second.Payout, second.PayoutStart = ExtraMax, 10, 140_000, 12
	second.Reserve = 15
	if p, err := second.Input().Clean(); err != nil || p != second {
		t.Errorf("with a second vintage: %+v, %v", p, err)
	}
	in := DefaultPlan.Input()
	in.Commitment, in.Multiple = "150\u202f000", "1,85"
	if p, err := in.Clean(); err != nil || p.Commitment != 150_000 || p.Multiple != 185 {
		t.Errorf("French numbers: %+v, %v", p, err)
	}

	for field, change := range map[string]func(*PlanInput){
		"commitment":    func(in *PlanInput) { in.Commitment = "999" },
		"horizon":       func(in *PlanInput) { in.Horizon = "41" },
		"vintages":      func(in *PlanInput) { in.Vintages = "21" }, // more than the 20 years
		"multiple":      func(in *PlanInput) { in.Multiple = "NaN" },
		"delay":         func(in *PlanInput) { in.Delay = "" },
		"extra":         func(in *PlanInput) { in.Extra = "3" },
		"dividends_end": func(in *PlanInput) { in.DividendsEnd = "0" },
		"payout":        func(in *PlanInput) { in.Payout = "x" },
		"payout_start":  func(in *PlanInput) { in.PayoutStart = "21" }, // more than the 20 years
		"reserve":       func(in *PlanInput) { in.Reserve = "91" },
		"dividends":     func(in *PlanInput) { in.Dividends = "-1" },
	} {
		in := DefaultPlan.Input()
		change(&in)
		_, err := in.Clean()
		var errs FieldErrors
		if !errors.As(err, &errs) || len(errs) != 1 || errs[field] == "" {
			t.Errorf("%s: got %#v", field, err)
		}
	}
	for _, multiple := range []string{"", "0", "0.49", "3.01", "Inf", "1e300", "-1"} {
		in := DefaultPlan.Input()
		in.Multiple = multiple
		if _, err := in.Clean(); err == nil {
			t.Errorf("multiple %q accepted", multiple)
		}
	}
}
