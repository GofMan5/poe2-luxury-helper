// Package query constructs official /api/trade2/search JSON payloads and web deep-links.
package query

import (
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"strings"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

// SearchRequest mirrors the POST /api/trade2/search/poe2/{league} JSON payload.
type SearchRequest struct {
	Query SearchQuery       `json:"query"`
	Sort  map[string]string `json:"sort"`
}

// SearchQuery holds filters sent to trade2.
type SearchQuery struct {
	Status  StatusFilter            `json:"status"`
	Name    string                  `json:"name,omitempty"`
	Type    string                  `json:"type,omitempty"`
	Stats   []StatGroup             `json:"stats,omitempty"`
	Filters map[string]FilterBucket `json:"filters,omitempty"`
}

// StatusFilter represents listing availability ("securable", "available", "online", "any").
type StatusFilter struct {
	Option string `json:"option"`
}

// StatGroup represents an AND/COUNT/NOT stat filter group.
type StatGroup struct {
	Type    string       `json:"type"`
	Filters []StatFilter `json:"filters"`
}

// StatFilter targets a single trade2 stat ID with optional min/max roll bounds.
type StatFilter struct {
	ID       string      `json:"id"`
	Value    *ValueRange `json:"value,omitempty"`
	Disabled bool        `json:"disabled"`
}

// ValueRange defines min/max constraints for numeric filters.
type ValueRange struct {
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`
}

// FilterBucket wraps named sub-filters under query.filters.<bucket>.filters.
type FilterBucket struct {
	Filters map[string]any `json:"filters"`
}

// Build serializes a trade2 search JSON payload for item and options.
func Build(item domain.Item, opts domain.TradeQueryOptions) ([]byte, error) {
	statusOpt := strings.TrimSpace(opts.StatusOption)
	if statusOpt == "" {
		statusOpt = "securable"
	}

	req := SearchRequest{
		Query: SearchQuery{
			Status:  StatusFilter{Option: statusOpt},
			Filters: make(map[string]FilterBucket),
		},
		Sort: map[string]string{"price": "asc"},
	}

	switch item.Rarity {
	case domain.RarityUnique:
		if item.Name != "" {
			req.Query.Name = item.Name
		}
		if item.BaseType != "" {
			req.Query.Type = item.BaseType
		}
	case domain.RarityCurrency, domain.RarityGem:
		if item.BaseType != "" {
			req.Query.Type = item.BaseType
		}
	default:
		if item.BaseType != "" {
			req.Query.Type = item.BaseType
		}
	}

	// Build stat filters from selected mods with matched StatIDs.
	pct := opts.ModRangePercent
	if pct < 0 {
		pct = 0
	}
	statFilters := make([]StatFilter, 0, len(item.Mods)+len(item.PseudoMods))
	for _, m := range item.Mods {
		if !m.Selected || m.StatID == "" {
			continue
		}
		sf := StatFilter{ID: m.StatID}
		if m.FilterMin != nil || m.FilterMax != nil {
			sf.Value = &ValueRange{Min: m.FilterMin, Max: m.FilterMax}
		} else if len(m.Values) > 0 {
			lo := applyMinVariance(m.PrimaryValue(), pct)
			sf.Value = &ValueRange{Min: &lo}
		}
		statFilters = append(statFilters, sf)
	}
	for _, p := range item.PseudoMods {
		if !p.Selected || p.ID == "" {
			continue
		}
		lo := applyMinVariance(p.Value, pct)
		statFilters = append(statFilters, StatFilter{
			ID:    p.ID,
			Value: &ValueRange{Min: &lo},
		})
	}
	if len(statFilters) > 0 {
		req.Query.Stats = []StatGroup{{Type: "and", Filters: statFilters}}
	}

	// Misc filters (ilvl, quality, corrupted).
	misc := make(map[string]any)
	if opts.UseItemLevel && item.ItemLevel > 0 {
		misc["ilvl"] = map[string]int{"min": item.ItemLevel}
	}
	if opts.UseQuality && item.Quality > 0 {
		misc["quality"] = map[string]int{"min": item.Quality}
	}
	if opts.UseCorrupted != nil {
		misc["corrupted"] = map[string]bool{"option": *opts.UseCorrupted}
	}
	if item.Class == domain.ClassGem && item.GemLevel > 0 {
		misc["gem_level"] = map[string]int{"min": item.GemLevel}
	}
	if len(misc) > 0 {
		req.Query.Filters["misc_filters"] = FilterBucket{Filters: misc}
	}

	// Map/Waystone tier filter.
	if opts.UseWaystoneTier && item.Waystone != nil && item.Waystone.Tier > 0 {
		req.Query.Filters["map_filters"] = FilterBucket{
			Filters: map[string]any{
				"map_tier": map[string]int{"min": item.Waystone.Tier, "max": item.Waystone.Tier},
			},
		}
	}

	if len(req.Query.Filters) == 0 {
		req.Query.Filters = nil
	}

	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal trade2 search payload: %w", err)
	}
	return data, nil
}

// TradeSearchURL returns the public browser URL for a trade2 search ID.
func TradeSearchURL(league, queryID string) string {
	return "https://www.pathofexile.com/trade2/search/poe2/" + url.PathEscape(league) + "/" + url.PathEscape(queryID)
}

// WikiURL returns the PoE2DB lookup URL for an item (EE2 Alt+W parity).
func WikiURL(item domain.Item) string {
	target := item.LookupKey()
	if target == "" {
		target = item.ItemClassRaw
	}
	return "https://poe2db.tw/us/search?q=" + url.QueryEscape(target)
}

func applyMinVariance(val float64, pct int) float64 {
	if val <= 0 || pct <= 0 {
		return math.Floor(val)
	}
	return math.Floor(val * (1.0 - float64(pct)/100.0))
}
