// Package statmatch maps parsed PoE2 modifier lines to official trade2 stat IDs
// and computes aggregated pseudo stats (total elemental resistances, attributes, etc.).
package statmatch

import (
	"strings"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/parser"
)

// BuildIndex builds an immutable fast hash index from raw trade2 StatEntry records.
func BuildIndex(version string, loadedAt int64, entries []domain.StatEntry) *domain.StatIndex {
	idx := &domain.StatIndex{
		Version:    version,
		LoadedAt:   loadedAt,
		ByID:       make(map[string]domain.StatEntry, len(entries)),
		ByTemplate: make(map[string][]domain.StatEntry, len(entries)),
		Entries:    entries,
	}
	for _, e := range entries {
		tmpl := e.Template
		if tmpl == "" {
			tmpl, _ = parser.NormalizeTemplate(e.Text)
		}
		e.Template = tmpl
		idx.ByID[e.ID] = e
		key := canonicalKey(tmpl)
		idx.ByTemplate[key] = append(idx.ByTemplate[key], e)
	}
	return idx
}

// DefaultCoreIndex returns a minimal built-in stat index used before /api/trade2/data/stats
// is downloaded (or in offline unit tests).
func DefaultCoreIndex() *domain.StatIndex {
	entries := []domain.StatEntry{
		{ID: "explicit.stat_3299347043", Text: "+# to maximum Life", Type: "explicit"},
		{ID: "explicit.stat_1050105434", Text: "+# to maximum Mana", Type: "explicit"},
		{ID: "explicit.stat_3372524247", Text: "+#% to Fire Resistance", Type: "explicit"},
		{ID: "explicit.stat_4220027924", Text: "+#% to Cold Resistance", Type: "explicit"},
		{ID: "explicit.stat_1671376347", Text: "+#% to Lightning Resistance", Type: "explicit"},
		{ID: "explicit.stat_2923486259", Text: "+#% to Chaos Resistance", Type: "explicit"},
		{ID: "explicit.stat_2901986750", Text: "+#% to all Elemental Resistances", Type: "explicit"},
		{ID: "explicit.stat_4080418644", Text: "+# to Strength", Type: "explicit"},
		{ID: "explicit.stat_3261801346", Text: "+# to Dexterity", Type: "explicit"},
		{ID: "explicit.stat_328541901", Text: "+# to Intelligence", Type: "explicit"},
		{ID: "explicit.stat_1379411836", Text: "+# to all Attributes", Type: "explicit"},
		{ID: "explicit.stat_3981240776", Text: "+# to Spirit", Type: "explicit"},
		{ID: "explicit.stat_2250533757", Text: "#% increased Movement Speed", Type: "explicit"},
		{ID: "explicit.stat_2866361420", Text: "#% increased Armour", Type: "explicit"},
		{ID: "explicit.stat_124859000", Text: "#% increased Evasion Rating", Type: "explicit"},
		{ID: "explicit.stat_4015621042", Text: "#% increased Energy Shield", Type: "explicit"},
		{ID: "explicit.stat_1509134228", Text: "#% increased Physical Damage", Type: "explicit"},
		{ID: "explicit.stat_3325883026", Text: "Regenerate # Life per second", Type: "explicit"},
		{ID: "explicit.stat_2306002879", Text: "#% increased Rarity of Items found", Type: "explicit"},
	}
	return BuildIndex("builtin-core", 0, entries)
}

// MatchItem resolves trade2 StatIDs for every mod on item and attaches pseudo stats.
func MatchItem(item *domain.Item, idx *domain.StatIndex) {
	if item == nil {
		return
	}
	if idx == nil {
		idx = DefaultCoreIndex()
	}

	for i := range item.Mods {
		m := &item.Mods[i]
		if m.StatID != "" {
			continue
		}
		key := canonicalKey(m.Template)
		cands := idx.ByTemplate[key]
		if len(cands) == 0 {
			// Retry without leading '+' since trade2 sometimes omits '+' on explicit templates.
			keyAlt := strings.TrimPrefix(key, "+")
			cands = idx.ByTemplate[keyAlt]
		}
		if len(cands) == 0 {
			continue
		}
		best := pickBestCandidate(cands, string(m.Kind))
		m.StatID = best.ID
		m.MatchScore = 1.0
	}

	limitInitialRareSelection(item)
	item.PseudoMods = ComputePseudoMods(item.Mods)
}

// limitInitialRareSelection keeps initial auto-search queries realistic for Rare items
// by selecting at most the 3 highest-priority matched mods instead of an overly strict 6-mod AND.
func limitInitialRareSelection(item *domain.Item) {
	if item.Rarity != domain.RarityRare {
		return
	}
	matched := 0
	for i := range item.Mods {
		if item.Mods[i].Selected && item.Mods[i].StatID != "" {
			matched++
		}
	}
	if matched <= 3 {
		return
	}
	type scored struct {
		idx   int
		score int
	}
	cands := make([]scored, 0, matched)
	for i, m := range item.Mods {
		if !m.Selected || m.StatID == "" {
			continue
		}
		sc := 10
		lc := strings.ToLower(m.Template)
		switch {
		case strings.Contains(lc, "movement speed"):
			sc = 100
		case strings.Contains(lc, "maximum life"), strings.Contains(lc, "spirit"):
			sc = 90
		case strings.Contains(lc, "to all elemental resistances"), strings.Contains(lc, "chaos resistance"):
			sc = 85
		case strings.Contains(lc, "resistance"):
			sc = 80
		case strings.Contains(lc, "physical damage"), strings.Contains(lc, "critical"):
			sc = 75
		case strings.Contains(lc, "energy shield"), strings.Contains(lc, "evasion"), strings.Contains(lc, "armour"):
			sc = 70
		case strings.Contains(lc, "strength"), strings.Contains(lc, "dexterity"), strings.Contains(lc, "intelligence"), strings.Contains(lc, "all attributes"):
			sc = 65
		}
		if m.Tier == 1 {
			sc += 20
		} else if m.Tier == 2 {
			sc += 10
		}
		cands = append(cands, scored{idx: i, score: sc})
	}
	for i := range item.Mods {
		item.Mods[i].Selected = false
	}
	for range min(3, len(cands)) {
		bestPos := 0
		for j := 1; j < len(cands); j++ {
			if cands[j].score > cands[bestPos].score {
				bestPos = j
			}
		}
		item.Mods[cands[bestPos].idx].Selected = true
		cands[bestPos].score = -1
	}
}

func pickBestCandidate(cands []domain.StatEntry, kind string) domain.StatEntry {
	for _, c := range cands {
		if strings.EqualFold(c.Type, kind) {
			return c
		}
	}
	for _, c := range cands {
		if strings.EqualFold(c.Type, "explicit") {
			return c
		}
	}
	return cands[0]
}

// ComputePseudoMods aggregates related PoE2 stats (Exiled Exchange 2 pseudo-stat parity).
func ComputePseudoMods(mods []domain.ItemMod) []domain.PseudoMod {
	var eleRes, chaosRes, totalAttr, totalLife, totalMana float64
	for _, m := range mods {
		lc := strings.ToLower(m.Template)
		val := m.PrimaryValue()
		switch {
		case strings.Contains(lc, "to all elemental resistances"):
			eleRes += val * 3
		case strings.Contains(lc, "to fire resistance"),
			strings.Contains(lc, "to cold resistance"),
			strings.Contains(lc, "to lightning resistance"):
			eleRes += val
		case strings.Contains(lc, "to chaos resistance"):
			chaosRes += val
		case strings.Contains(lc, "to all attributes"):
			totalAttr += val * 3
		case strings.Contains(lc, "to strength"),
			strings.Contains(lc, "to dexterity"),
			strings.Contains(lc, "to intelligence"):
			totalAttr += val
		case strings.Contains(lc, "to maximum life"):
			totalLife += val
		case strings.Contains(lc, "to maximum mana"):
			totalMana += val
		}
	}

	out := make([]domain.PseudoMod, 0, 5)
	if eleRes > 0 {
		out = append(out, PseudoTotalEleRes(eleRes))
	}
	if eleRes+chaosRes > 0 && chaosRes > 0 {
		out = append(out, domain.PseudoMod{
			ID:    "pseudo.pseudo_total_resistance",
			Label: "Total Resistance",
			Value: eleRes + chaosRes,
		})
	}
	if totalAttr > 0 {
		out = append(out, domain.PseudoMod{
			ID:    "pseudo.pseudo_total_all_attributes",
			Label: "Total Attributes",
			Value: totalAttr,
		})
	}
	if totalLife > 0 {
		out = append(out, domain.PseudoMod{
			ID:    "pseudo.pseudo_total_life",
			Label: "Total Life",
			Value: totalLife,
		})
	}
	if totalMana > 0 {
		out = append(out, domain.PseudoMod{
			ID:    "pseudo.pseudo_total_mana",
			Label: "Total Mana",
			Value: totalMana,
		})
	}
	return out
}

// PseudoTotalEleRes builds the standard total elemental resistance pseudo stat.
func PseudoTotalEleRes(val float64) domain.PseudoMod {
	return domain.PseudoMod{
		ID:    "pseudo.pseudo_total_elemental_resistance",
		Label: "Total Elemental Resistance",
		Value: val,
	}
}

func canonicalKey(tmpl string) string {
	return strings.ToLower(strings.Join(strings.Fields(tmpl), " "))
}
