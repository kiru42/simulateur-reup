package web

import (
	"math"
	"strconv"
	"strings"
)

// French typography: a narrow no-break space groups the digits, a no-break
// space comes before the unit.
const (
	narrowSpace = "\u202f"
	hardSpace   = "\u00a0"
	minus       = "\u2212"
)

// euros writes an amount in cents, rounded to the euro: 310 000 €.
func euros(cents int64) string {
	n := int64(math.Round(float64(cents) / 100))
	sign := ""
	if n < 0 {
		sign, n = minus, -n
	}
	digits := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i, d := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteString(narrowSpace)
		}
		b.WriteRune(d)
	}
	return sign + b.String() + hardSpace + "€"
}

// count writes a whole number, its digits grouped.
func count(n int) string { return strings.TrimSuffix(euros(int64(n)*100), hardSpace+"€") }

// shortEuros writes an amount in cents for an axis: 50 k€, 1,2 M€.
func shortEuros(cents int64) string {
	value, unit := float64(cents)/100, "€"
	switch size := math.Abs(value); {
	case size >= 1e6:
		value, unit = value/1e6, "M€"
	case size >= 1e3:
		value, unit = value/1e3, "k€"
	}
	return decimal(value, 1) + hardSpace + unit
}

// decimal writes n with at most places decimals, and a comma.
func decimal(n float64, places int) string {
	scale := math.Pow(10, float64(places))
	s := strconv.FormatFloat(math.Round(n*scale)/scale, 'f', -1, 64)
	return strings.Replace(strings.Replace(s, ".", ",", 1), "-", minus, 1)
}
