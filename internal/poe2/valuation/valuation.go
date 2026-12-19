// Package valuation provides pure math for currency conversion, outlier trimming,
// price-fix detection, and human-readable formatting.
package valuation

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

// DefaultRates returns conservative fallback ratios until live economy sync completes.
func DefaultRates() domain.CurrencyRates {
	return domain.CurrencyRates{
		ChaosPerDivine:  30,
		ChaosPerExalt:   0.5,
		ExaltPerDivine:  60,
		ChaosPerAlchemy: 0.25,
		ChaosPerRegal:   0.3,
	}
}

// NormalizeRates fills derived ratios safely when at least core chaos ratios exist.
func NormalizeRates(r domain.CurrencyRates) domain.CurrencyRates {
	if r.ChaosPerExalt <= 0 {
		r.ChaosPerExalt = DefaultRates().ChaosPerExalt
	}
	if r.ChaosPerDivine <= 0 {
		r.ChaosPerDivine = DefaultRates().ChaosPerDivine
	}
	if r.ExaltPerDivine <= 0 {
		r.ExaltPerDivine = r.ChaosPerDivine / r.ChaosPerExalt
	}
	return r
}

// ToExalt converts a PriceAmount into Exalted Orbs using live rates.
func ToExalt(p domain.PriceAmount, rates domain.CurrencyRates) float64 {
	rates = NormalizeRates(rates)
	switch strings.ToLower(strings.TrimSpace(p.Currency)) {
	case "exalted", "exalt", "ex", "exa":
		return p.Value
	case "divine", "div":
		return p.Value * rates.ExaltPerDivine
	case "chaos", "c":
		return p.Value / rates.ChaosPerExalt
	case "alchemy", "alch":
		return p.Value * (rates.ChaosPerAlchemy / rates.ChaosPerExalt)
	case "regal":
		return p.Value * (rates.ChaosPerRegal / rates.ChaosPerExalt)
	default:
		return p.Value
	}
}

// ToDivine converts a PriceAmount into Divine Orbs using live rates.
func ToDivine(p domain.PriceAmount, rates domain.CurrencyRates) float64 {
	rates = NormalizeRates(rates)
	if rates.ExaltPerDivine <= 0 {
		return 0
	}
	return ToExalt(p, rates) / rates.ExaltPerDivine
}

// Summarize computes robust price statistics with IQR-based outlier trimming.
func Summarize(listings []domain.TradeListing, rates domain.CurrencyRates) *domain.PriceStats {
	rates = NormalizeRates(rates)
	vals := make([]float64, 0, len(listings))
	for _, l := range listings {
		v := l.ExaltValue
		if v <= 0 && l.Price.Value > 0 {
			v = ToExalt(l.Price, rates)
		}
		if v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0) {
			vals = append(vals, v)
		}
	}
	if len(vals) == 0 {
		return nil
	}

	slices.Sort(vals)
	rawCount := len(vals)

	// Detect potential price-fixing when cheapest listing is dramatically below median.
	rawMedian := percentile(vals, 50)
	priceFix := rawCount >= 4 && vals[0] < rawMedian*0.45

	trimmed := trimOutliers(vals)
	if len(trimmed) == 0 {
		trimmed = vals
	}

	displayCurrency := "exalted"
	scale := 1.0
	medianEx := percentile(trimmed, 50)
	if rates.ExaltPerDivine > 0 && medianEx >= rates.ExaltPerDivine*0.85 {
		displayCurrency = "divine"
		scale = 1.0 / rates.ExaltPerDivine
	}

	var sum float64
	for _, v := range trimmed {
		sum += v
	}

	conf := "low"
	switch {
	case len(trimmed) >= 10:
		conf = "high"
	case len(trimmed) >= 4:
		conf = "medium"
	}

	return &domain.PriceStats{
		Count:         len(trimmed),
		RawCount:      rawCount,
		OutliersCut:   rawCount - len(trimmed),
		Currency:      displayCurrency,
		Min:           trimmed[0] * scale,
		P25:           percentile(trimmed, 25) * scale,
		Median:        medianEx * scale,
		P75:           percentile(trimmed, 75) * scale,
		Max:           trimmed[len(trimmed)-1] * scale,
		Mean:          (sum / float64(len(trimmed))) * scale,
		Confidence:    conf,
		PriceFixAlert: priceFix,
	}
}

func trimOutliers(sorted []float64) []float64 {
	if len(sorted) < 5 {
		return sorted
	}
	q1 := percentile(sorted, 25)
	q3 := percentile(sorted, 75)
	iqr := q3 - q1
	if iqr <= 0 {
		return sorted
	}
	lo := q1 - 1.5*iqr
	hi := q3 + 1.5*iqr
	out := make([]float64, 0, len(sorted))
	for _, v := range sorted {
		if v >= lo && v <= hi {
			out = append(out, v)
		}
	}
	return out
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if len(sorted) == 1 {
		return sorted[0]
	}
	rank := (p / 100.0) * float64(len(sorted)-1)
	lo := int(math.Floor(rank))
	hi := int(math.Ceil(rank))
	if lo == hi {
		return sorted[lo]
	}
	frac := rank - float64(lo)
	return sorted[lo] + frac*(sorted[hi]-sorted[lo])
}

// FormatPrice formats a value and currency into a compact overlay badge string.
func FormatPrice(val float64, currency string) string {
	unit := shortUnit(currency)
	switch {
	case val >= 100:
		return fmt.Sprintf("%.0f %s", val, unit)
	case val >= 10:
		return fmt.Sprintf("%.1f %s", val, unit)
	default:
		return fmt.Sprintf("%.2f %s", val, unit)
	}
}

func shortUnit(currency string) string {
	switch strings.ToLower(strings.TrimSpace(currency)) {
	case "divine", "div":
		return "div"
	case "exalted", "exalt", "ex", "exa":
		return "ex"
	case "chaos", "c":
		return "c"
	case "alchemy", "alch":
		return "alch"
	case "regal":
		return "reg"
	default:
		return currency
	}
}
