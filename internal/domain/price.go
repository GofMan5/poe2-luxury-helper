package domain

import "time"

// PriceAmount represents a monetary amount in a named PoE2 currency.
type PriceAmount struct {
	Value    float64 `json:"value"`
	Currency string  `json:"currency"` // e.g., "divine", "exalted", "chaos"
}

// EconomyItem is a normalized price record aggregated from poe.ninja / poe2scout.
type EconomyItem struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	BaseType    string    `json:"base_type,omitempty"`
	Category    string    `json:"category"` // Currency, UniqueWeapon, UncutGems, etc.
	ChaosValue  float64   `json:"chaos_value"`
	ExaltValue  float64   `json:"exalt_value"`
	DivineValue float64   `json:"divine_value"`
	Volume      float64   `json:"volume"`
	Change24h   float64   `json:"change_24h"` // percent change (-100..+inf)
	Sparkline   []float64 `json:"sparkline,omitempty"`
	IconURL     string    `json:"icon_url,omitempty"`
	Source      string    `json:"source"` // "poe.ninja" or "poe2scout"
	UpdatedAt   time.Time `json:"updated_at"`
}

// CurrencyRates stores exchange ratios normalized to chaos orbs.
type CurrencyRates struct {
	ChaosPerDivine  float64 `json:"chaos_per_divine"`
	ChaosPerExalt   float64 `json:"chaos_per_exalt"`
	ExaltPerDivine  float64 `json:"exalt_per_divine"`
	ChaosPerAlchemy float64 `json:"chaos_per_alchemy"`
	ChaosPerRegal   float64 `json:"chaos_per_regal"`
}

// EconomySnapshot is an immutable snapshot swapped atomically via atomic.Pointer.
type EconomySnapshot struct {
	League    string                 `json:"league"`
	Rates     CurrencyRates          `json:"rates"`
	Items     map[string]EconomyItem `json:"items"` // lowercase lookup key -> item
	ByID      map[string]EconomyItem `json:"by_id"` // stable id -> item
	Sources   []string               `json:"sources"`
	UpdatedAt time.Time              `json:"updated_at"`
}

// Lookup searches the snapshot using case-insensitive key matching.
func (s *EconomySnapshot) Lookup(key string) (EconomyItem, bool) {
	if s == nil || len(s.Items) == 0 {
		return EconomyItem{}, false
	}
	item, ok := s.Items[normalizeKey(key)]
	return item, ok
}

func normalizeKey(s string) string {
	b := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		b = append(b, c)
	}
	return string(b)
}

// TradeListing represents a single listing returned from /api/trade2/fetch.
type TradeListing struct {
	ID            string      `json:"id"`
	ItemName      string      `json:"item_name"`
	ItemLevel     int         `json:"item_level"`
	Corrupted     bool        `json:"corrupted"`
	Price         PriceAmount `json:"price"`
	ExaltValue    float64     `json:"exalt_value"`
	DivineValue   float64     `json:"divine_value"`
	AccountName   string      `json:"account_name"`
	CharacterName string      `json:"character_name"`
	IndexedAt     time.Time   `json:"indexed_at"`
	Status        string      `json:"status"` // "securable", "online", "offline", "afk"
	WhisperToken  string      `json:"whisper_token,omitempty"`
	WhisperText   string      `json:"whisper_text,omitempty"`
	IconURL       string      `json:"icon_url,omitempty"`
	Note          string      `json:"note,omitempty"`
	ExplicitMods  []string    `json:"explicit_mods,omitempty"`
}

// PriceStats holds robust summary statistics after outlier trimming.
type PriceStats struct {
	Count         int     `json:"count"`
	RawCount      int     `json:"raw_count"`
	OutliersCut   int     `json:"outliers_cut"`
	Currency      string  `json:"currency"` // primary display currency ("exalted" or "divine")
	Min           float64 `json:"min"`
	P25           float64 `json:"p25"`
	Median        float64 `json:"median"`
	P75           float64 `json:"p75"`
	Max           float64 `json:"max"`
	Mean          float64 `json:"mean"`
	Confidence    string  `json:"confidence"` // "high", "medium", "low"
	PriceFixAlert bool    `json:"price_fix_alert"`
}

// PriceCheckResult bundles fast local valuation and optional live trade2 listings.
type PriceCheckResult struct {
	Item        Item           `json:"item"`
	LocalMatch  *EconomyItem   `json:"local_match,omitempty"`
	SearchID    string         `json:"search_id,omitempty"`
	SearchURL   string         `json:"search_url,omitempty"`
	WikiURL     string         `json:"wiki_url,omitempty"`
	TotalFound  int            `json:"total_found"`
	Listings    []TradeListing `json:"listings,omitempty"`
	Stats       *PriceStats    `json:"stats,omitempty"`
	MapReport   *MapReport     `json:"map_report,omitempty"`
	StatusOpt   string         `json:"status_option"`
	FetchedAt   time.Time      `json:"fetched_at"`
	LoadingLive bool           `json:"loading_live"`
	ErrorText   string         `json:"error_text,omitempty"`
}

// ModSeverity classifies a waystone/map modifier danger level.
type ModSeverity string

// ModSeverity values for waystone modifier risk ratings.
const (
	SeverityGood   ModSeverity = "good"
	SeveritySafe   ModSeverity = "safe"
	SeverityWarn   ModSeverity = "warn"
	SeverityDanger ModSeverity = "danger"
)

// MapModAssessment holds the danger classification for one modifier line.
type MapModAssessment struct {
	Text     string      `json:"text"`
	Severity ModSeverity `json:"severity"`
	Reason   string      `json:"reason,omitempty"`
}

// MapReport summarizes a Waystone/Map Check evaluation.
type MapReport struct {
	Tier        int                `json:"tier"`
	AreaLevel   int                `json:"area_level"`
	DropChance  int                `json:"drop_chance"`
	Quantity    int                `json:"quantity"`
	Rarity      int                `json:"rarity"`
	PackSize    int                `json:"pack_size"`
	Revives     int                `json:"revives"`
	DeliriumPct int                `json:"delirium_pct"`
	DangerCount int                `json:"danger_count"`
	WarnCount   int                `json:"warn_count"`
	Overall     ModSeverity        `json:"overall"`
	Mods        []MapModAssessment `json:"mods"`
	StashRegex  string             `json:"stash_regex"`
}

// RateLimitStatus exposes current adaptive limiter state to the overlay HUD.
type RateLimitStatus struct {
	Policy        string        `json:"policy"`
	ActiveHits    int           `json:"active_hits"`
	MaxHits       int           `json:"max_hits"`
	Window        time.Duration `json:"window"`
	CooldownUntil time.Time     `json:"cooldown_until"`
	Throttled     bool          `json:"throttled"`
}
