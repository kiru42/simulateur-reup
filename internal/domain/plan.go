package domain

import (
	"math"
	"strconv"
	"strings"
)

// Plan is what a simulation starts from: the same amount committed to a new
// vintage every year.
type Plan struct {
	Commitment   int64 // euros committed to each vintage
	Vintages     int   // vintages subscribed, one a year from year 1
	Horizon      int   // years simulated
	Multiple     int64 // gross distributions over commitment, in hundredths: 170 is 1.70x
	Delay        int   // years by which every distribution comes late
	Dividends    int64 // euros the investing holding receives every year, from year 1
	DividendsEnd int   // the last year of dividends, 0 when they don't stop
	Payout       int64 // euros the holding pays its owner every year, until the horizon
	PayoutStart  int   // the first year of Payout, 0 for the earliest the treasury can keep up
	Extra        Extra // vintages taken on top of the yearly one
	Reserve      int64 // percent of the holding, cash and shares, that the extras and the earliest payout leave in cash
}

// Extra is how many vintages a plan takes on top of the yearly one, in the
// years the holding's treasury allows it. Each is the same amount again.
type Extra int

const (
	ExtraNone Extra = iota
	ExtraOne        // one more at most
	ExtraMax        // as many as the treasury allows
)

// DefaultPlan is the illustration of Altaroc's page, run over its 20 years, in
// a holding that receives dividends. Those are this app's addition.
var DefaultPlan = Plan{Commitment: 100_000, Vintages: 20, Horizon: 20, Multiple: referenceMultiple, Dividends: 50_000}

// The limits of a plan. They keep the charts readable; they are not Altaroc's
// subscription terms.
const (
	MinCommitment, MaxCommitment = 1_000, 10_000_000
	MinHorizon, MaxHorizon       = 5, 40
	MinMultiple, MaxMultiple     = 50, 300
	MaxDelay                     = 3
	MaxDividends                 = 10_000_000 // received or paid
	MaxReserve                   = 90
)

// The calendar of one vintage, in percent of the commitment, year 1 first.
//
// Altaroc publishes the calls (20% a year for five years) and, for 100 k€
// committed every year, the net flow of the whole programme: -20, -40, -60,
// -70, -80, -40, 0, 25, 50, then 70 k€ a year. The distributions are deduced
// from those: add the programme's calls back, then take the difference from
// one year to the next. They total 170, the 1.7x Altaroc also publishes.
var (
	callCalendar         = [...]int64{20, 20, 20, 20, 20}
	distributionCalendar = [...]int64{0, 0, 0, 10, 10, 40, 40, 25, 25, 20}
)

const referenceMultiple = 170 // the sum of distributionCalendar

// dividend is what the holding receives in a year, in cents.
func (p Plan) dividend(year int) int64 {
	if p.DividendsEnd > 0 && year > p.DividendsEnd {
		return 0
	}
	return p.Dividends * 100
}

// payout is what the holding pays its owner in a year, in cents, when the
// first payout is in the year from, 0 for none.
func (p Plan) payout(year, from int) int64 {
	if from == 0 || year < from || year > p.Horizon {
		return 0
	}
	return p.Payout * 100
}

// PlanInput is a plan as typed in the form.
type PlanInput struct {
	Commitment, Vintages, Horizon, Multiple, Delay, Dividends, Extra string
	DividendsEnd                                                     string // empty when they don't stop
	Payout                                                           string
	PayoutStart                                                      string // empty for the earliest
	Reserve                                                          string
}

// Input is p as the form shows it.
func (p Plan) Input() PlanInput {
	end := ""
	if p.DividendsEnd > 0 {
		end = strconv.Itoa(p.DividendsEnd)
	}
	start := ""
	if p.PayoutStart > 0 {
		start = strconv.Itoa(p.PayoutStart)
	}
	return PlanInput{
		Payout:       strconv.FormatInt(p.Payout, 10),
		PayoutStart:  start,
		Reserve:      strconv.FormatInt(p.Reserve, 10),
		DividendsEnd: end,
		Extra:        strconv.Itoa(int(p.Extra)),
		Commitment:   strconv.FormatInt(p.Commitment, 10),
		Vintages:     strconv.Itoa(p.Vintages),
		Horizon:      strconv.Itoa(p.Horizon),
		Multiple:     strings.Replace(strconv.FormatFloat(float64(p.Multiple)/100, 'f', -1, 64), ".", ",", 1),
		Delay:        strconv.Itoa(p.Delay),
		Dividends:    strconv.FormatInt(p.Dividends, 10),
	}
}

// Clean reads the typed values; what's wrong comes back as FieldErrors.
func (in PlanInput) Clean() (Plan, error) {
	errs := FieldErrors{}
	whole := func(field, raw string, low, high int64, message string) int64 {
		n, err := strconv.ParseInt(withoutSpaces(raw), 10, 64)
		if err != nil || n < low || n > high {
			errs.Add(field, message)
		}
		return n
	}
	p := Plan{
		Extra: Extra(whole("extra", in.Extra, int64(ExtraNone), int64(ExtraMax),
			"Choisissez combien de millésimes supplémentaires prendre.")),
		Commitment: whole("commitment", in.Commitment, MinCommitment, MaxCommitment,
			"L'engagement annuel doit être un nombre entier entre 1 000 € et 10 000 000 €."),
		Horizon: int(whole("horizon", in.Horizon, MinHorizon, MaxHorizon,
			"La durée doit être comprise entre 5 et 40 ans.")),
		Vintages: int(whole("vintages", in.Vintages, 1, MaxHorizon,
			"Le nombre de millésimes doit être compris entre 1 et 40.")),
		Delay: int(whole("delay", in.Delay, 0, MaxDelay,
			"Le retard des distributions doit être compris entre 0 et 3 ans.")),
		Dividends: whole("dividends", in.Dividends, 0, MaxDividends,
			"Les dividendes doivent être un nombre entier entre 0 € et 10 000 000 €."),
		Payout: whole("payout", in.Payout, 0, MaxDividends,
			"Votre dividende doit être un nombre entier entre 0 € et 10 000 000 €."),
		Reserve: whole("reserve", in.Reserve, 0, MaxReserve,
			"La trésorerie à garder doit être un nombre entier entre 0 et 90 %."),
	}
	if withoutSpaces(in.PayoutStart) != "" {
		p.PayoutStart = int(whole("payout_start", in.PayoutStart, 1, MaxHorizon,
			"La première année de versement doit être comprise entre 1 et 40, ou vide pour commencer dès que possible."))
	}
	if withoutSpaces(in.DividendsEnd) != "" {
		p.DividendsEnd = int(whole("dividends_end", in.DividendsEnd, 1, MaxHorizon,
			"La dernière année de dividendes doit être comprise entre 1 et 40, ou vide s'ils ne s'arrêtent pas."))
	}
	multiple, err := strconv.ParseFloat(strings.Replace(withoutSpaces(in.Multiple), ",", ".", 1), 64)
	// Written so that NaN is refused too.
	if err == nil && multiple*100 >= MinMultiple-0.5 && multiple*100 <= MaxMultiple+0.5 {
		p.Multiple = int64(math.Round(multiple * 100))
	}
	if p.Multiple < MinMultiple || p.Multiple > MaxMultiple {
		errs.Add("multiple", "Le multiple doit être compris entre 0,5 et 3.")
	}
	if len(errs) == 0 && p.Vintages > p.Horizon {
		errs.Add("vintages", "Le nombre de millésimes ne peut pas dépasser la durée simulée.")
	}
	if len(errs) == 0 && p.PayoutStart > p.Horizon {
		errs.Add("payout_start", "La première année de versement ne peut pas dépasser la durée simulée.")
	}
	return p, errs.Err()
}

// withoutSpaces drops the spaces that group digits, no-break ones included.
func withoutSpaces(s string) string { return strings.Join(strings.Fields(s), "") }
