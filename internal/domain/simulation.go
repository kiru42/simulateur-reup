package domain

import (
	"math"
	"slices"
)

// Year is one year of a simulation. Amounts are in cents.
type Year struct {
	Number       int
	Commitments  int   // new commitments of the year
	Call         int64 // called by all the vintages
	Distribution int64 // paid by all the vintages
	Reinvested   int64 // the part of Distribution that pays Call
	Pocket       int64 // the part of Call the investor pays
	Surplus      int64 // the part of Distribution left to the investor
	Balance      int64 // surpluses minus payments since year 1
	Dividend     int64 // received by the holding
	Payout       int64 // paid by the holding to its owner
	Cash         int64 // the holding's treasury: dividends received minus paid so far, plus Balance
	Value        int64 // estimated value of the shares still held
}

// CashShare is the percentage of the holding, its treasury and its shares,
// that is in cash. 0 when it has none.
func (y Year) CashShare() int {
	if y.Cash <= 0 {
		return 0
	}
	return int(float64(y.Cash) / float64(y.Cash+y.Value) * 100)
}

// Simulation is a plan, year after year, before tax.
type Simulation struct {
	Plan            Plan
	Years           []Year
	MaxEffort       int64       // the most the investor is ever out of pocket, in cents
	SelfFunded      int         // first year from which distributions pay every call, 0 if none
	Breakeven       int         // first year from which Balance stays at 0 or more, 0 if none
	Shortfall       int64       // the most Cash is ever below zero, in cents
	ShortfallYear   int         // the year of Shortfall, 0 if none
	Extras          int         // vintages taken on top of the yearly ones
	FirstExtra      int         // the year of the first, 0 if none
	Single          *Simulation // the same plan without them, nil if it takes none by choice
	PayoutFrom      int         // first year of payout, 0 if none
	PayoutKept      bool        // Cash stays at 0 or more from PayoutFrom on
	TotalPayout     int64       // in cents
	LateShortfall   int64       // the most Cash is below zero if distributions slip by a year
	LateYear        int         // the year of LateShortfall, 0 if none
	CallsLeft       int64       // called after the last year simulated, in cents
	TotalCalls      int64       // in cents
	TotalReinvested int64
	Rate            float64 // yearly rate of return of one vintage
}

// Last is the final year simulated.
func (s *Simulation) Last() Year { return s.Years[len(s.Years)-1] }

// ReinvestedShare is the percentage of the calls that distributions paid.
func (s *Simulation) ReinvestedShare() int {
	return int(s.TotalReinvested * 100 / s.TotalCalls)
}

// Simulate runs a valid plan.
func Simulate(p Plan) *Simulation {
	calls, distributions := vintageFlows(p)
	rate := internalRate(calls, distributions)
	values := vintageValues(calls, distributions, rate)

	s := &Simulation{Plan: p, Years: make([]Year, p.Horizon), Rate: rate}
	unit := vintageRoom(p, calls, distributions, values)
	room := projectedRoom(p, unit)
	s.PayoutFrom = payoutStart(p, room)
	withdraw(room, p, s.PayoutFrom)
	counts := commitments(p, room, unit)
	for start, count := range counts {
		s.Years[start].Commitments = count
		s.Extras += count - 1
		if count > 1 && s.FirstExtra == 0 {
			s.FirstExtra = start + 1
		}
		for age := range calls {
			if start+age >= p.Horizon {
				s.CallsLeft += calls[age] * int64(count)
				continue
			}
			y := &s.Years[start+age]
			y.Call += calls[age] * int64(count)
			y.Distribution += distributions[age] * int64(count)
			y.Value += values[age] * int64(count)
		}
	}
	if p.Extra != ExtraNone {
		single := p
		single.Extra = ExtraNone
		s.Single = Simulate(single)
	}
	s.LateShortfall, s.LateYear = lateShortfall(p, counts, s.PayoutFrom)

	var balance, dividends int64
	s.PayoutKept = s.PayoutFrom > 0
	for i := range s.Years {
		y := &s.Years[i]
		y.Number = i + 1
		y.Reinvested = min(y.Call, y.Distribution)
		y.Pocket = y.Call - y.Reinvested
		y.Surplus = y.Distribution - y.Reinvested
		balance += y.Surplus - y.Pocket
		y.Balance = balance
		s.MaxEffort = max(s.MaxEffort, -balance)
		y.Dividend = p.dividend(y.Number)
		y.Payout = p.payout(y.Number, s.PayoutFrom)
		s.TotalPayout += y.Payout
		dividends += y.Dividend - y.Payout
		y.Cash = balance + dividends
		if y.Cash < 0 && y.Number >= s.PayoutFrom {
			s.PayoutKept = false
		}
		if -y.Cash > s.Shortfall {
			s.Shortfall, s.ShortfallYear = -y.Cash, y.Number
		}
		s.TotalCalls += y.Call
		s.TotalReinvested += y.Reinvested
	}
	s.SelfFunded = s.selfFunded()
	s.Breakeven = s.breakeven()
	return s
}

// lateShortfall is how much the holding would lack, and when, if it made these
// commitments and payouts, and every distribution then came a year later than projected.
func lateShortfall(p Plan, counts []int, payoutFrom int) (shortfall int64, year int) {
	p.Delay++
	calls, distributions := vintageFlows(p)
	net := make([]int64, p.Horizon+len(calls))
	for start, count := range counts {
		for age := range calls {
			net[start+age] += (distributions[age] - calls[age]) * int64(count)
		}
	}
	var cash int64
	for i := range net {
		cash += net[i] + p.dividend(i+1) - p.payout(i+1, payoutFrom)
		if -cash > shortfall {
			shortfall, year = -cash, i+1
		}
	}
	return shortfall, year
}

// The room of a year is what the holding has beyond its reserve: it is zero
// when cash is exactly p.Reserve percent of cash and shares together, and
// negative below. Scaled by 100 to stay whole, it is
//
//	(100 - reserve) x cash - reserve x value
//
// so the rooms of several vintages add up. Without a reserve, it is the cash.

// vintageRoom is what one vintage adds to the room, by age; after its life,
// the last value holds.
func vintageRoom(p Plan, calls, distributions, values []int64) []int64 {
	unit := make([]int64, len(calls))
	var net int64
	for age := range calls {
		net += distributions[age] - calls[age]
		unit[age] = (100-p.Reserve)*net - p.Reserve*values[age]
	}
	return unit
}

// projectedRoom is the room at the end of each year with the yearly vintages
// alone. It looks past the horizon, where the last calls are.
func projectedRoom(p Plan, unit []int64) []int64 {
	room := make([]int64, p.Horizon+len(unit))
	var dividends int64
	for i := range room {
		dividends += p.dividend(i + 1)
		room[i] = (100 - p.Reserve) * dividends
	}
	for start := range p.Vintages {
		subscribe(room[start:], unit, 1)
	}
	return room
}

// subscribe adds to room count vintages started in its first year.
func subscribe(room, unit []int64, count int) {
	for year := range room {
		room[year] += unit[min(year, len(unit)-1)] * int64(count)
	}
}

// payoutStart is the first year of payout: the plan's or, when it leaves the
// choice, the earliest from which the projected room stays at zero or more with
// a full payout every year until the horizon. 0 if there is none.
func payoutStart(p Plan, room []int64) int {
	if p.Payout == 0 {
		return 0
	}
	if p.PayoutStart > 0 {
		return p.PayoutStart
	}
	for start := 1; start <= p.Horizon; start++ {
		left := slices.Clone(room)
		withdraw(left, p, start)
		if slices.Min(left[start-1:]) >= 0 {
			return start
		}
	}
	return 0
}

// withdraw takes from room the payouts that begin in the year from.
func withdraw(room []int64, p Plan, from int) {
	var paid int64
	for i := range room {
		paid += p.payout(i+1, from)
		room[i] -= (100 - p.Reserve) * paid
	}
}

// commitments is how many times each year's vintage is subscribed: once, and
// more when the plan asks for it and the holding can follow. It can when room,
// projected with the yearly vintages and the payouts, stays at zero or more
// from that year to the last call. The projection counts on future
// distributions, as the rest of the plan does. The earliest years are served
// first.
func commitments(p Plan, room, unit []int64) []int {
	counts := make([]int, p.Vintages)
	for start := range counts {
		counts[start] = 1
		extra := 0
		switch p.Extra {
		case ExtraOne:
			extra = min(affordable(room[start:], unit), 1)
		case ExtraMax:
			extra = affordable(room[start:], unit)
		}
		counts[start] += extra
		subscribe(room[start:], unit, extra)
	}
	return counts
}

// affordable is how many more vintages, started in the first year of room,
// leave it at zero or more every year. The first call bounds it.
func affordable(room, unit []int64) int {
	most := int64(math.MaxInt64)
	for year, amount := range room {
		change := unit[min(year, len(unit)-1)]
		switch {
		case amount+min(change, 0) < 0:
			return 0
		case change < 0:
			most = min(most, amount/-change)
		}
	}
	return int(most)
}

// selfFunded looks back from the last call: years without one prove nothing.
func (s *Simulation) selfFunded() int {
	first := 0
	for i := len(s.Years) - 1; i >= 0; i-- {
		y := s.Years[i]
		if y.Pocket > 0 {
			break
		}
		if y.Call > 0 {
			first = y.Number
		}
	}
	return first
}

func (s *Simulation) breakeven() int {
	first := 0
	for i := len(s.Years) - 1; i >= 0 && s.Years[i].Balance >= 0; i-- {
		first = s.Years[i].Number
	}
	return first
}

// vintageFlows are the calls and distributions of one vintage, in cents, by
// age. Both slices have the length of the vintage's life.
func vintageFlows(p Plan) (calls, distributions []int64) {
	life := len(distributionCalendar) + p.Delay
	calls, distributions = make([]int64, life), make([]int64, life)
	for age, percent := range callCalendar {
		calls[age] = p.Commitment * percent // euros x percent = cents
	}
	total := p.Commitment * p.Multiple
	left := total
	for age, weight := range distributionCalendar {
		amount := total * weight / referenceMultiple
		if age == len(distributionCalendar)-1 {
			amount = left // what rounding left over
		}
		distributions[age+p.Delay] = amount
		left -= amount
	}
	return calls, distributions
}

// internalRate is the yearly rate that brings the flows' present value to
// zero. Calls come before distributions, so there is one, found by halving.
func internalRate(calls, distributions []int64) float64 {
	low, high := -0.9, 2.0
	for range 100 {
		rate := (low + high) / 2
		var present float64
		for age := range calls {
			present += float64(distributions[age]-calls[age]) / math.Pow(1+rate, float64(age))
		}
		if present > 0 {
			low = rate
		} else {
			high = rate
		}
	}
	return (low + high) / 2
}

// vintageValues estimates what one vintage is worth at the end of each year:
// its flows compounded at its own rate of return, which ends at zero with the
// last distribution. A real fund is valued on its companies instead.
func vintageValues(calls, distributions []int64, rate float64) []int64 {
	values := make([]int64, len(calls))
	var value float64
	for age := range calls {
		value = value*(1+rate) + float64(calls[age]-distributions[age])
		values[age] = max(0, int64(math.Round(value)))
	}
	return values
}
