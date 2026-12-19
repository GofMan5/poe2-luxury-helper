// Package domain defines pure Go models, events, and port interfaces shared across
// POE2 Luxury Helper. It MUST NOT import OS, UI, HTTP, or database packages.
package domain

import "time"

// Rarity represents a Path of Exile 2 item rarity tier.
type Rarity string

const (
	// RarityNormal is a white/normal item.
	RarityNormal Rarity = "Normal"
	// RarityMagic is a blue/magic item.
	RarityMagic Rarity = "Magic"
	// RarityRare is a yellow/rare item.
	RarityRare Rarity = "Rare"
	// RarityUnique is a brown/orange unique item.
	RarityUnique Rarity = "Unique"
	// RarityCurrency covers stackable currency, runes, soul cores, fragments, etc.
	RarityCurrency Rarity = "Currency"
	// RarityGem covers skill, spirit, support, and uncut gems.
	RarityGem Rarity = "Gem"
	// RarityQuest represents quest items.
	RarityQuest Rarity = "Quest"
	// RarityUnknown is used when the rarity line is absent or unrecognized.
	RarityUnknown Rarity = "Unknown"
)

// ItemClass identifies broad PoE2 item classifications used by parser and query builders.
type ItemClass string

// ItemClass values for parsed PoE2 items.
const (
	ClassUnknown   ItemClass = "Unknown"
	ClassCurrency  ItemClass = "Currency"
	ClassGem       ItemClass = "Gem"
	ClassFlask     ItemClass = "Flask"
	ClassCharm     ItemClass = "Charm"
	ClassWaystone  ItemClass = "Waystone"
	ClassTablet    ItemClass = "Tablet"
	ClassRune      ItemClass = "Rune"
	ClassSoulCore  ItemClass = "Soul Core"
	ClassJewel     ItemClass = "Jewel"
	ClassRelic     ItemClass = "Relic"
	ClassWeapon    ItemClass = "Weapon"
	ClassArmour    ItemClass = "Armour"
	ClassAccessory ItemClass = "Accessory"
	ClassQuiver    ItemClass = "Quiver"
	ClassShield    ItemClass = "Shield"
	ClassFocus     ItemClass = "Focus"
)

// DamageRange holds a min-max numeric damage roll.
type DamageRange struct {
	Min float64
	Max float64
}

// Average returns the midpoint of the damage range.
func (d DamageRange) Average() float64 {
	return (d.Min + d.Max) / 2.0
}

// WeaponStats captures parsed weapon attack and DPS characteristics.
type WeaponStats struct {
	Physical   DamageRange
	Elemental  DamageRange
	Chaos      DamageRange
	Fire       DamageRange
	Cold       DamageRange
	Lightning  DamageRange
	CritChance float64
	AttacksPer float64
	PhysDPS    float64
	ElemDPS    float64
	ChaosDPS   float64
	TotalDPS   float64
	NormPDPS20 float64 // projected at 20% quality when applicable
}

// ArmourStats captures defensive values parsed from armour, shields, and foci.
type ArmourStats struct {
	Armour       int
	Evasion      int
	EnergyShield int
	BlockChance  int
	Spirit       int
}

// WaystoneStats captures PoE2 waystone/map properties.
type WaystoneStats struct {
	Tier             int
	DropChancePct    int
	ItemRarityPct    int
	ItemQuantityPct  int
	PackSizePct      int
	MonsterRarityPct int
	MagicMonstersPct int
	RareMonstersPct  int
	Revives          int
	DeliriumPct      int
	AreaLevel        int
}

// Requirements holds equip requirements.
type Requirements struct {
	Level int
	Str   int
	Dex   int
	Int   int
}

// Item is the canonical parsed representation of a PoE2 item from clipboard text.
type Item struct {
	RawText        string
	ItemClassRaw   string
	Class          ItemClass
	Rarity         Rarity
	Name           string // Unique/Rare given name (empty for Normal/Magic/Currency)
	BaseType       string // Base item type (e.g., "Gold Ring", "Divine Orb")
	StackSize      int
	StackMax       int
	ItemLevel      int
	Quality        int
	GemLevel       int
	Sockets        int
	RuneSockets    int
	SocketedRunes  []string
	Requirements   Requirements
	Weapon         *WeaponStats
	Armour         *ArmourStats
	Waystone       *WaystoneStats
	Corrupted      bool
	Unidentified   bool
	Mirrored       bool
	Sanctified     bool
	Desecrated     bool
	Split          bool
	AdvancedCopied bool // true when copied via Ctrl+Alt+C (contains tier/affix headers)
	StashTab       string
	Note           string
	Mods           []ItemMod
	PseudoMods     []PseudoMod
	ParsedAt       time.Time
}

// DisplayName returns the best human-readable title for the item.
func (i Item) DisplayName() string {
	if i.Name != "" && i.BaseType != "" && i.Name != i.BaseType {
		return i.Name + " — " + i.BaseType
	}
	if i.Name != "" {
		return i.Name
	}
	if i.BaseType != "" {
		return i.BaseType
	}
	return i.ItemClassRaw
}

// LookupKey returns a normalized lowercase key for fast economy cache lookups.
func (i Item) LookupKey() string {
	if i.Rarity == RarityUnique && i.Name != "" {
		return i.Name
	}
	return i.BaseType
}

// ModCountByKind counts parsed prefix and suffix modifiers.
func (i Item) ModCountByKind() (prefixes, suffixes int) {
	for _, m := range i.Mods {
		switch m.Affix {
		case AffixPrefix:
			prefixes++
		case AffixSuffix:
			suffixes++
		}
	}
	return prefixes, suffixes
}
