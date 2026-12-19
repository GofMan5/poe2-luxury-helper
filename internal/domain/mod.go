package domain

// ModKind classifies the origin/section of a PoE2 modifier.
type ModKind string

// ModKind values indicating the origin of a modifier.
const (
	ModImplicit   ModKind = "implicit"
	ModEnchant    ModKind = "enchant"
	ModRune       ModKind = "rune"
	ModExplicit   ModKind = "explicit"
	ModCrafted    ModKind = "crafted"
	ModDesecrated ModKind = "desecrated"
	ModFractured  ModKind = "fractured"
	ModSanctified ModKind = "sanctified"
)

// AffixKind indicates whether a modifier is a prefix or suffix (from Ctrl+Alt+C).
type AffixKind string

// AffixKind values distinguishing prefixes and suffixes.
const (
	AffixUnknown AffixKind = ""
	AffixPrefix  AffixKind = "prefix"
	AffixSuffix  AffixKind = "suffix"
)

// ItemMod represents a single parsed modifier line on an item.
type ItemMod struct {
	RawText     string    // Original line text (e.g., "+35% to Cold Resistance")
	Template    string    // Normalized template (e.g., "+#% to Cold Resistance")
	Kind        ModKind   // implicit, explicit, rune, enchant, desecrated, etc.
	Affix       AffixKind // prefix, suffix, or unknown
	AffixName   string    // e.g., "of the Yeti"
	Tier        int       // 1 = T1 (best), 0 = unknown
	Tags        []string  // e.g., ["elemental", "cold", "resistance"]
	Values      []float64 // Extracted numeric rolls in order
	RangeMin    float64   // Tier min roll (if Ctrl+Alt+C provided it)
	RangeMax    float64   // Tier max roll (if Ctrl+Alt+C provided it)
	HasRange    bool
	StatID      string // Matched official trade2 stat ID (e.g., "explicit.stat_...")
	MatchScore  float64
	Selected    bool     // Whether enabled in price-check filter UI
	FilterMin   *float64 // User-adjustable trade query min filter
	FilterMax   *float64 // User-adjustable trade query max filter
	RollPercent float64  // 0..100 position inside [RangeMin, RangeMax]
}

// PrimaryValue returns the average of extracted numeric values, or 0 if none.
func (m ItemMod) PrimaryValue() float64 {
	if len(m.Values) == 0 {
		return 0
	}
	var sum float64
	for _, v := range m.Values {
		sum += v
	}
	return sum / float64(len(m.Values))
}

// PseudoMod represents an aggregated virtual stat (e.g., Total Elemental Resistance).
type PseudoMod struct {
	ID       string
	Label    string
	Value    float64
	Selected bool
}

// StatEntry mirrors one searchable stat entry from /api/trade2/data/stats.
type StatEntry struct {
	ID       string `json:"id"`
	Text     string `json:"text"`
	Type     string `json:"type"` // explicit, implicit, enchant, rune, pseudo, etc.
	Template string `json:"template,omitempty"`
	Category string `json:"category,omitempty"`
	Negated  bool   `json:"negated,omitempty"`
}

// StatIndex holds an immutable, read-only index of trade2 stats for lock-free lookups.
type StatIndex struct {
	Version    string
	LoadedAt   int64
	ByID       map[string]StatEntry
	ByTemplate map[string][]StatEntry // normalized lowercase template -> candidates
	Entries    []StatEntry
}
