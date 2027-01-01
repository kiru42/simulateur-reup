package web

import (
	"fmt"
	"math"
	"strings"

	"github.com/kiru42/simulateur-reup/internal/domain"
)

// The charts are SVG drawn here, in the units of their viewBox. Nothing is
// styled inline: the content security policy forbids it.
const (
	chartWidth, chartHeight  = 760.0, 310.0
	plotLeft, plotRight      = 64.0, 748.0
	plotTop, plotBottom      = 24.0, 268.0
	maxBarWidth, barGap      = 24.0, 2.0
	barRadius, labelDistance = 4.0, 7.0
)

type chartTick struct {
	Y     float64
	Label string
	Zero  bool
}

// chartBand is a year's column: its label, and the area that shows its figures.
type chartBand struct {
	X, Width, Center float64
	Label            string // empty when the axis would be too crowded
	Tip              string
}

type chartShape struct{ Class, Path string }

type chartLabel struct {
	X, Y         float64
	Text, Anchor string
}

type chart struct {
	Title  string // for screen readers
	Ticks  []chartTick
	Bands  []chartBand
	Bars   []chartShape
	Lines  []chartShape
	Labels []chartLabel
}

// scale maps amounts to heights, on rounded bounds.
type scale struct{ low, high, step float64 }

func newScale(low, high int64) scale {
	span := math.Max(float64(high-low), 1)
	step := math.Pow(10, math.Floor(math.Log10(span/5)))
	for _, factor := range []float64{1, 2, 5, 10} {
		if span/(step*factor) <= 6 {
			step *= factor
			break
		}
	}
	return scale{math.Floor(float64(low)/step) * step, math.Ceil(float64(high)/step) * step, step}
}

func (s scale) y(cents int64) float64 {
	return plotBottom - (float64(cents)-s.low)/(s.high-s.low)*(plotBottom-plotTop)
}

func (s scale) ticks() []chartTick {
	var ticks []chartTick
	for i := range int(math.Round((s.high-s.low)/s.step)) + 1 {
		cents := int64(math.Round(s.low + float64(i)*s.step))
		ticks = append(ticks, chartTick{Y: s.y(cents), Label: shortEuros(cents), Zero: cents == 0})
	}
	return ticks
}

func bands(years []domain.Year, tip func(domain.Year) string) []chartBand {
	width := (plotRight - plotLeft) / float64(len(years))
	list := make([]chartBand, len(years))
	for i, y := range years {
		x := plotLeft + float64(i)*width
		list[i] = chartBand{X: x, Width: width, Center: x + width/2, Tip: tip(y)}
		if len(years) <= 25 || y.Number == 1 || y.Number%5 == 0 {
			list[i].Label = fmt.Sprint(y.Number)
		}
	}
	return list
}

// flowChart shows who pays each year's calls: the investor below zero; above,
// what the distributions pay and what they leave.
func flowChart(s *domain.Simulation) chart {
	var low, high int64
	worst, tallest := s.Years[0], s.Years[0]
	for _, y := range s.Years {
		low, high = min(low, -y.Pocket), max(high, y.Distribution)
		if y.Pocket > worst.Pocket {
			worst = y
		}
		if y.Distribution > tallest.Distribution {
			tallest = y
		}
	}
	sc := newScale(low, high)
	c := chart{
		Title: "Par année : ce que vous payez, les distributions réinvesties et les distributions excédentaires",
		Ticks: sc.ticks(),
		Bands: bands(s.Years, func(y domain.Year) string {
			return fmt.Sprintf("Année %d\nNouveaux engagements : %s\nAppels de fonds : %s\nDe votre poche : %s\nDistributions réinvesties : %s\nDistributions excédentaires : %s",
				y.Number, count(y.Commitments), euros(y.Call), euros(y.Pocket), euros(y.Reinvested), euros(y.Surplus))
		}),
	}
	for i, y := range s.Years {
		band := c.Bands[i]
		width := math.Min(maxBarWidth, band.Width*0.7)
		x := band.Center - width/2
		zero := sc.y(0)
		if y.Pocket > 0 {
			c.Bars = append(c.Bars, chartShape{"fill-pocket", barPath(x, width, zero+barGap/2, sc.y(-y.Pocket), true)})
		}
		if y.Reinvested > 0 {
			c.Bars = append(c.Bars, chartShape{"fill-reinvested", barPath(x, width, zero-barGap/2, sc.y(y.Reinvested), y.Surplus == 0)})
		}
		if y.Surplus > 0 {
			c.Bars = append(c.Bars, chartShape{"fill-surplus", barPath(x, width, sc.y(y.Reinvested)-barGap, sc.y(y.Distribution), true)})
		}
		if y.Number == worst.Number && y.Pocket > 0 {
			c.Labels = append(c.Labels, chartLabel{band.Center, sc.y(-y.Pocket) + labelDistance + 8, shortEuros(-y.Pocket), "middle"})
		}
		if y.Number == tallest.Number && y.Surplus > 0 {
			c.Labels = append(c.Labels, chartLabel{band.Center, sc.y(y.Distribution) - labelDistance, "+" + shortEuros(y.Surplus), "middle"})
		}
	}
	return c
}

// barPath draws a bar from one height to another, its far end rounded or not.
func barPath(x, width, from, to float64, rounded bool) string {
	radius := 0.0
	if rounded {
		radius = math.Min(barRadius, math.Min(math.Abs(to-from), width/2))
	}
	shoulder := to + radius // the end is above the start
	if to > from {
		shoulder = to - radius
	}
	return fmt.Sprintf("M%.1f %.1fV%.1fQ%.1f %.1f %.1f %.1fH%.1fQ%.1f %.1f %.1f %.1fV%.1fZ",
		x, from, shoulder, x, to, x+radius, to, x+width-radius, x+width, to, x+width, shoulder, from)
}

// wealthChart shows the holding's treasury, the programme's own balance, which
// leaves the dividends out, and the estimated value of the shares.
func wealthChart(s *domain.Simulation) chart {
	var low, high int64
	for _, y := range s.Years {
		low, high = min(low, y.Balance), max(high, y.Cash, y.Value)
	}
	sc := newScale(low, high)
	c := chart{
		Title: "Par année : trésorerie de la holding, solde du programme seul et valeur estimée des parts",
		Ticks: sc.ticks(),
		Bands: bands(s.Years, func(y domain.Year) string {
			return fmt.Sprintf("Année %d\nTrésorerie de la holding : %s (%d %%)\nVersé à vous dans l'année : %s\nSolde du programme seul : %s\nValeur estimée des parts : %s", y.Number, euros(y.Cash), y.CashShare(), euros(y.Payout), euros(y.Balance), euros(y.Value))
		}),
	}
	var cash, balance, value []string
	lowest := 0
	for i, y := range s.Years {
		x := c.Bands[i].Center
		cash = append(cash, fmt.Sprintf("%.1f %.1f", x, sc.y(y.Cash)))
		balance = append(balance, fmt.Sprintf("%.1f %.1f", x, sc.y(y.Balance)))
		value = append(value, fmt.Sprintf("%.1f %.1f", x, sc.y(y.Value)))
		if y.Balance < s.Years[lowest].Balance {
			lowest = i
		}
	}
	c.Lines = []chartShape{
		{"stroke-reinvested", "M" + strings.Join(value, "L")},
		{"stroke-pocket", "M" + strings.Join(balance, "L")},
		{"stroke-surplus", "M" + strings.Join(cash, "L")},
	}
	c.Labels = []chartLabel{{c.Bands[lowest].Center, sc.y(s.Years[lowest].Balance) + labelDistance + 8, shortEuros(s.Years[lowest].Balance), "middle"}}
	return c
}
