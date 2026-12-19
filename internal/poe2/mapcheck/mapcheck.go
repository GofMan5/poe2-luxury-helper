// Package mapcheck evaluates PoE2 Waystone/Map modifiers for build hazards
// and builds compact stash-tab regex strings (Exiled Exchange 2 Map Check parity).
package mapcheck

import (
	"fmt"
	"strings"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

// DefaultDangerMods lists common hazardous PoE2 waystone mod substrings.
var DefaultDangerMods = []string{
	"temporal chains",
	"elemental weakness",
	"reduced recovery",
	"cannot regenerate",
	"critical hit",
	"extra damage as",
	"monster attack speed",
	"penetrate",
	"less armour",
	"less evasion",
}

// DefaultWarnMods lists moderate warning PoE2 waystone mod substrings.
var DefaultWarnMods = []string{
	"chilled ground",
	"burning ground",
	"shocked ground",
	"cursed with",
	"maximum resistances",
	"more monster life",
	"stuns",
}

// Evaluate assesses a Waystone item against danger and warn substring rules.
func Evaluate(item domain.Item, dangerRules, warnRules []string) *domain.MapReport {
	if len(dangerRules) == 0 {
		dangerRules = DefaultDangerMods
	}
	if len(warnRules) == 0 {
		warnRules = DefaultWarnMods
	}

	report := &domain.MapReport{
		Overall: domain.SeveritySafe,
	}
	if item.Waystone != nil {
		report.Tier = item.Waystone.Tier
		report.AreaLevel = item.Waystone.AreaLevel
		report.DropChance = item.Waystone.DropChancePct
		report.Quantity = item.Waystone.ItemQuantityPct
		report.Rarity = item.Waystone.ItemRarityPct
		report.PackSize = item.Waystone.PackSizePct
		report.Revives = item.Waystone.Revives
		report.DeliriumPct = item.Waystone.DeliriumPct
	}

	for _, m := range item.Mods {
		lc := strings.ToLower(m.RawText)
		ass := domain.MapModAssessment{
			Text:     m.RawText,
			Severity: domain.SeveritySafe,
		}
		switch {
		case matchesAny(lc, dangerRules):
			ass.Severity = domain.SeverityDanger
			ass.Reason = "matches danger rule"
			report.DangerCount++
		case matchesAny(lc, warnRules):
			ass.Severity = domain.SeverityWarn
			ass.Reason = "matches warn rule"
			report.WarnCount++
		case strings.Contains(lc, "waystone drop chance"),
			strings.Contains(lc, "rarity of items"),
			strings.Contains(lc, "quantity of items"),
			strings.Contains(lc, "pack size"),
			strings.Contains(lc, "rare monsters"):
			ass.Severity = domain.SeverityGood
		}
		report.Mods = append(report.Mods, ass)
	}

	switch {
	case report.DangerCount > 0:
		report.Overall = domain.SeverityDanger
	case report.WarnCount > 0:
		report.Overall = domain.SeverityWarn
	default:
		report.Overall = domain.SeveritySafe
	}

	report.StashRegex = BuildStashRegex(dangerRules, nil, 0, 0)
	return report
}

// BuildStashRegex generates a compact PoE2 stash-tab search regex (kept <= 250 chars).
// avoid terms are negated with "!", want terms are OR-matched, and optional minTier/minQuant
// append compact numeric patterns.
func BuildStashRegex(avoid, want []string, minQuant, minRarity int) string {
	parts := make([]string, 0, 4)

	if len(avoid) > 0 {
		tokens := make([]string, 0, len(avoid))
		for _, a := range avoid {
			t := shortToken(a)
			if t != "" {
				tokens = append(tokens, t)
			}
		}
		if len(tokens) > 0 {
			parts = append(parts, `"!`+strings.Join(tokens, "|")+`"`)
		}
	}

	if len(want) > 0 {
		tokens := make([]string, 0, len(want))
		for _, w := range want {
			t := shortToken(w)
			if t != "" {
				tokens = append(tokens, t)
			}
		}
		if len(tokens) > 0 {
			parts = append(parts, `"`+strings.Join(tokens, "|")+`"`)
		}
	}

	if minQuant > 0 {
		parts = append(parts, fmt.Sprintf(`"m q.*(%d|\d{3})%%"`, minQuant))
	}
	if minRarity > 0 {
		parts = append(parts, fmt.Sprintf(`"rarity.*(%d|\d{3})%%"`, minRarity))
	}

	return strings.Join(parts, " ")
}

func matchesAny(lc string, rules []string) bool {
	for _, r := range rules {
		r = strings.ToLower(strings.TrimSpace(r))
		if r != "" && strings.Contains(lc, r) {
			return true
		}
	}
	return false
}

// shortToken picks a concise, unique-enough lowercase fragment for compact stash regexes.
func shortToken(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return ""
	}
	repl := strings.NewReplacer(".", "", ",", "", "%", "", "+", "", "(", "", ")", "")
	s = repl.Replace(s)
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return ""
	}
	// Keep up to 2 short keywords for readability and brevity.
	best := fields[0]
	if len(best) > 6 {
		best = best[:6]
	}
	if len(fields) >= 2 && len(best) <= 4 {
		second := fields[1]
		if len(second) > 4 {
			second = second[:4]
		}
		best = best + " " + second
	}
	return best
}
