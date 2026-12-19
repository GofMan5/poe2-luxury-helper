// Package parser parses Path of Exile 2 clipboard item text (both Ctrl+C and Ctrl+Alt+C
// advanced descriptions) into canonical domain.Item structures. Zero OS or network deps.
package parser

import (
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

// ErrEmptyClipboard is returned when clipboard input contains no text.
var ErrEmptyClipboard = errors.New("clipboard text is empty")

// ErrNotPoEItem is returned when clipboard text does not look like a PoE2 item dump.
var ErrNotPoEItem = errors.New("text is not a valid path of exile 2 item")

const sectionSep = "--------"

var (
	reAdvHeader = regexp.MustCompile(`^\{\s*(Prefix|Suffix|Implicit|Corrupted|Enchant|Master Crafted|Desecrated|Rune|Sanctified)?\s*Modifier\s*"([^"]+)"(?:\s*\(Tier:\s*(\d+)\))?(?:\s*[—-]\s*([^}]+))?\s*\}$`)
	reRollRange = regexp.MustCompile(`\(([+-]?\d+(?:\.\d+)?)\s*[-–]\s*([+-]?\d+(?:\.\d+)?)\)`)
	reNumber    = regexp.MustCompile(`[+-]?\d+(?:\.\d+)?`)
	reStack     = regexp.MustCompile(`^(\d[\d,]*)\s*/\s*(\d[\d,]*)$`)
	rePhysDmg   = regexp.MustCompile(`^(\d+(?:\.\d+)?)\s*-\s*(\d+(?:\.\d+)?)`)
	rePct       = regexp.MustCompile(`([+-]?\d+)\s*%`)
	reFirstInt  = regexp.MustCompile(`([+-]?\d+)`)
	reModTag    = regexp.MustCompile(`\s*\((implicit|enchant|rune|crafted|fractured|augmented|desecrated|sanctified)\)\s*$`)
)

// Parse converts raw clipboard text into a domain.Item.
func Parse(raw string) (domain.Item, error) {
	cleaned := strings.TrimSpace(strings.ReplaceAll(raw, "\r\n", "\n"))
	cleaned = strings.ReplaceAll(cleaned, "\r", "\n")
	if cleaned == "" {
		return domain.Item{}, ErrEmptyClipboard
	}
	if !strings.Contains(cleaned, "Rarity:") &&
		!strings.Contains(cleaned, "Item Class:") &&
		!strings.Contains(cleaned, "Редкость:") &&
		!strings.Contains(cleaned, "Класс предмета:") {
		return domain.Item{}, ErrNotPoEItem
	}

	item := domain.Item{
		RawText:  cleaned,
		Rarity:   domain.RarityUnknown,
		Class:    domain.ClassUnknown,
		ParsedAt: time.Now(),
	}

	sections := splitSections(cleaned)
	if len(sections) == 0 {
		return domain.Item{}, ErrNotPoEItem
	}

	// Parse header section first (always contains Item Class / Rarity / Name / BaseType).
	parseHeader(sections[0], &item)

	// Parse remaining sections semantically instead of by brittle section index.
	sawItemLevel := false
	sawModHeader := false
	for idx := 1; idx < len(sections); idx++ {
		lines := sections[idx]
		if len(lines) == 0 {
			continue
		}
		first := lines[0]

		switch {
		case first == "Requirements:", first == "Требования:":
			parseRequirements(lines[1:], &item.Requirements)
			continue
		case strings.HasPrefix(first, "Flavour Text:"), strings.HasPrefix(first, "Художественный текст:"):
			continue
		case first == "Unidentified", first == "Неопознано":
			item.Unidentified = true
			continue
		case first == "Corrupted", first == "Осквернено":
			item.Corrupted = true
			continue
		case first == "Mirrored", first == "Отражено":
			item.Mirrored = true
			continue
		case first == "Split", first == "Разделено":
			item.Split = true
			continue
		case first == "Sanctified", first == "Освящено":
			item.Sanctified = true
			continue
		case first == "Desecrated", first == "Осквернённый", first == "Осквернено ритуалом":
			item.Desecrated = true
			continue
		}

		// Properties / metadata blocks appear before Item Level or when keyed with ":".
		if isPropertySection(lines) && !sawModHeader {
			if parseProperties(lines, &item) {
				sawItemLevel = true
			}
			continue
		}

		if strings.HasPrefix(first, "Note:") {
			item.Note = strings.TrimSpace(strings.TrimPrefix(first, "Note:"))
			continue
		}
		if strings.HasPrefix(first, "Stash Tab:") {
			item.StashTab = strings.TrimSpace(strings.TrimPrefix(first, "Stash Tab:"))
			continue
		}
		if strings.HasPrefix(first, "Item Notice:") {
			continue
		}

		// Modifier section (either Ctrl+Alt+C advanced blocks or regular Ctrl+C lines).
		if hasAdvancedHeader(lines) {
			item.AdvancedCopied = true
			sawModHeader = true
			parseAdvancedMods(lines, &item)
			continue
		}

		if sawItemLevel || hasModLine(lines) || item.Class == domain.ClassWaystone || item.Class == domain.ClassTablet {
			parseSimpleMods(lines, &item)
		}
	}

	finalizeWeaponDPS(&item)
	return item, nil
}

func splitSections(s string) [][]string {
	rawBlocks := strings.Split(s, sectionSep)
	sections := make([][]string, 0, len(rawBlocks))
	for _, block := range rawBlocks {
		lines := make([]string, 0, 8)
		for line := range strings.SplitSeq(block, "\n") {
			t := strings.TrimSpace(line)
			if t != "" {
				lines = append(lines, t)
			}
		}
		if len(lines) > 0 {
			sections = append(sections, lines)
		}
	}
	return sections
}

func parseHeader(lines []string, item *domain.Item) {
	names := make([]string, 0, 2)
	for _, line := range lines {
		switch {
		case strings.HasPrefix(line, "Item Class:"):
			item.ItemClassRaw = strings.TrimSpace(strings.TrimPrefix(line, "Item Class:"))
			item.Class = classifyItemClass(item.ItemClassRaw)
		case strings.HasPrefix(line, "Класс предмета:"):
			item.ItemClassRaw = strings.TrimSpace(strings.TrimPrefix(line, "Класс предмета:"))
			item.Class = classifyItemClass(item.ItemClassRaw)
		case strings.HasPrefix(line, "Rarity:"):
			r := strings.TrimSpace(strings.TrimPrefix(line, "Rarity:"))
			item.Rarity = parseRarity(r)
		case strings.HasPrefix(line, "Редкость:"):
			r := strings.TrimSpace(strings.TrimPrefix(line, "Редкость:"))
			item.Rarity = parseRarity(r)
		default:
			names = append(names, line)
		}
	}

	switch len(names) {
	case 1:
		item.BaseType = names[0]
	case 2:
		item.Name = names[0]
		item.BaseType = names[1]
	default:
		if len(names) > 2 {
			item.Name = names[0]
			item.BaseType = names[len(names)-1]
		}
	}

	if item.Rarity == domain.RarityCurrency && item.Class == domain.ClassUnknown {
		item.Class = domain.ClassCurrency
	}
	if item.Rarity == domain.RarityGem && item.Class == domain.ClassUnknown {
		item.Class = domain.ClassGem
	}
}

func parseRarity(r string) domain.Rarity {
	switch strings.ToLower(r) {
	case "normal", "обычный", "обычная", "обычное":
		return domain.RarityNormal
	case "magic", "волшебный", "волшебная", "волшебное":
		return domain.RarityMagic
	case "rare", "редкий", "редкая", "редкое":
		return domain.RarityRare
	case "unique", "уникальный", "уникальная", "уникальное":
		return domain.RarityUnique
	case "currency", "валюта":
		return domain.RarityCurrency
	case "gem", "камень":
		return domain.RarityGem
	case "quest", "задание":
		return domain.RarityQuest
	default:
		return domain.RarityUnknown
	}
}

func classifyItemClass(raw string) domain.ItemClass {
	lc := strings.ToLower(raw)
	switch {
	case strings.Contains(lc, "currency"), strings.Contains(lc, "stackable"), strings.Contains(lc, "валют"):
		return domain.ClassCurrency
	case strings.Contains(lc, "waystone"), strings.Contains(lc, "map"), strings.Contains(lc, "путев"), strings.Contains(lc, "карт"):
		return domain.ClassWaystone
	case strings.Contains(lc, "tablet"), strings.Contains(lc, "скрижал"):
		return domain.ClassTablet
	case strings.Contains(lc, "soul core"), strings.Contains(lc, "сердцевин"):
		return domain.ClassSoulCore
	case strings.Contains(lc, "rune"), strings.Contains(lc, "рун"):
		return domain.ClassRune
	case strings.Contains(lc, "gem"), strings.Contains(lc, "камн"):
		return domain.ClassGem
	case strings.Contains(lc, "charm"), strings.Contains(lc, "оберег"):
		return domain.ClassCharm
	case strings.Contains(lc, "flask"), strings.Contains(lc, "флакон"):
		return domain.ClassFlask
	case strings.Contains(lc, "jewel"), strings.Contains(lc, "самоцвет"):
		return domain.ClassJewel
	case strings.Contains(lc, "relic"), strings.Contains(lc, "реликв"):
		return domain.ClassRelic
	case strings.Contains(lc, "quiver"), strings.Contains(lc, "колчан"):
		return domain.ClassQuiver
	case strings.Contains(lc, "shield"), strings.Contains(lc, "buckler"), strings.Contains(lc, "щит"):
		return domain.ClassShield
	case strings.Contains(lc, "focus"), strings.Contains(lc, "фокус"):
		return domain.ClassFocus
	case strings.Contains(lc, "ring"), strings.Contains(lc, "amulet"), strings.Contains(lc, "belt"),
		strings.Contains(lc, "кольц"), strings.Contains(lc, "амулет"), strings.Contains(lc, "пояс"):
		return domain.ClassAccessory
	case strings.Contains(lc, "armour"), strings.Contains(lc, "helmet"), strings.Contains(lc, "glove"), strings.Contains(lc, "boot"),
		strings.Contains(lc, "доспех"), strings.Contains(lc, "шлем"), strings.Contains(lc, "перчат"), strings.Contains(lc, "сапог"):
		return domain.ClassArmour
	case strings.Contains(lc, "bow"), strings.Contains(lc, "crossbow"), strings.Contains(lc, "wand"),
		strings.Contains(lc, "staff"), strings.Contains(lc, "stave"), strings.Contains(lc, "sceptre"),
		strings.Contains(lc, "sword"), strings.Contains(lc, "axe"), strings.Contains(lc, "mace"),
		strings.Contains(lc, "spear"), strings.Contains(lc, "flail"), strings.Contains(lc, "dagger"),
		strings.Contains(lc, "claw"), strings.Contains(lc, "лук"), strings.Contains(lc, "арбалет"),
		strings.Contains(lc, "жезл"), strings.Contains(lc, "посох"), strings.Contains(lc, "скипетр"),
		strings.Contains(lc, "меч"), strings.Contains(lc, "топор"), strings.Contains(lc, "булав"),
		strings.Contains(lc, "коп"), strings.Contains(lc, "кинжал"):
		return domain.ClassWeapon
	default:
		return domain.ClassUnknown
	}
}

func isPropertySection(lines []string) bool {
	propHits := 0
	for _, line := range lines {
		if strings.HasPrefix(line, "Item Level:") || strings.HasPrefix(line, "Уровень предмета:") ||
			strings.HasPrefix(line, "Quality:") || strings.HasPrefix(line, "Качество:") ||
			strings.HasPrefix(line, "Stack Size:") || strings.HasPrefix(line, "Размер стопки:") ||
			strings.HasPrefix(line, "Sockets:") || strings.HasPrefix(line, "Гнезда:") || strings.HasPrefix(line, "Гнёзда:") ||
			strings.HasPrefix(line, "Level:") || strings.HasPrefix(line, "Уровень:") ||
			strings.HasPrefix(line, "Armour:") || strings.HasPrefix(line, "Броня:") ||
			strings.HasPrefix(line, "Evasion Rating:") || strings.HasPrefix(line, "Уклонение:") ||
			strings.HasPrefix(line, "Energy Shield:") || strings.HasPrefix(line, "Энергетический щит:") ||
			strings.HasPrefix(line, "Spirit:") || strings.HasPrefix(line, "Дух:") ||
			strings.HasPrefix(line, "Block chance:") || strings.HasPrefix(line, "Шанс блока:") ||
			strings.HasPrefix(line, "Physical Damage:") || strings.HasPrefix(line, "Физический урон:") ||
			strings.HasPrefix(line, "Elemental Damage:") || strings.HasPrefix(line, "Урон от стихий:") ||
			strings.HasPrefix(line, "Chaos Damage:") || strings.HasPrefix(line, "Урон хаосом:") ||
			strings.HasPrefix(line, "Critical Hit Chance:") || strings.HasPrefix(line, "Шанс крит.") ||
			strings.HasPrefix(line, "Attacks per Second:") || strings.HasPrefix(line, "Атак в секунду:") ||
			strings.HasPrefix(line, "Waystone Tier:") || strings.HasPrefix(line, "Уровень путевого камня:") ||
			strings.HasPrefix(line, "Area Level:") || strings.HasPrefix(line, "Уровень области:") ||
			strings.HasPrefix(line, "Waystone Drop Chance:") || strings.HasPrefix(line, "Шанс выпадения путевого камня:") ||
			strings.HasPrefix(line, "Item Rarity:") || strings.HasPrefix(line, "Редкость предметов:") ||
			strings.HasPrefix(line, "Item Quantity:") || strings.HasPrefix(line, "Количество предметов:") ||
			strings.HasPrefix(line, "Monster Pack Size:") || strings.HasPrefix(line, "Размер групп монстров:") ||
			strings.HasPrefix(line, "Monster Rarity:") ||
			strings.HasPrefix(line, "Magic Monsters:") ||
			strings.HasPrefix(line, "Rare Monsters:") ||
			strings.HasPrefix(line, "Revives Available:") || strings.HasPrefix(line, "Доступно возрождений:") ||
			strings.HasPrefix(line, "Delirium:") || strings.HasPrefix(line, "Делириум:") ||
			strings.HasPrefix(line, "Note:") || strings.HasPrefix(line, "Примечание:") ||
			strings.HasPrefix(line, "Stash Tab:") ||
			strings.HasPrefix(line, "Item Notice:") {
			propHits++
		}
	}
	return propHits > 0
}

func parseRequirements(lines []string, req *domain.Requirements) {
	for _, line := range lines {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		n := parseFirstInt(v)
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "level", "уровень":
			req.Level = n
		case "str", "strength", "сила", "сил":
			req.Str = n
		case "dex", "dexterity", "ловкость", "ловк", "лов":
			req.Dex = n
		case "int", "intelligence", "интеллект", "инт":
			req.Int = n
		}
	}
}

func parseProperties(lines []string, item *domain.Item) bool {
	sawILvl := false
	for _, line := range lines {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key := strings.TrimSpace(k)
		val := strings.TrimSpace(v)
		switch key {
		case "Item Level", "Уровень предмета":
			item.ItemLevel = parseFirstInt(val)
			sawILvl = true
		case "Quality", "Качество":
			item.Quality = parsePctOrInt(val)
		case "Level", "Уровень":
			item.GemLevel = parseFirstInt(val)
		case "Stack Size", "Размер стопки":
			if m := reStack.FindStringSubmatch(val); m != nil {
				item.StackSize = parseIntClean(m[1])
				item.StackMax = parseIntClean(m[2])
			}
		case "Sockets", "Гнезда", "Гнёзда":
			for tok := range strings.FieldsSeq(val) {
				item.Sockets++
				if tok == "S" || strings.Contains(tok, "S") {
					item.RuneSockets++
				}
			}
		case "Armour", "Броня":
			ensureArmour(item).Armour = parseFirstInt(val)
		case "Evasion Rating", "Уклонение":
			ensureArmour(item).Evasion = parseFirstInt(val)
		case "Energy Shield", "Энергетический щит":
			ensureArmour(item).EnergyShield = parseFirstInt(val)
		case "Block chance", "Шанс блока":
			ensureArmour(item).BlockChance = parsePctOrInt(val)
		case "Spirit", "Дух":
			ensureArmour(item).Spirit = parseFirstInt(val)
		case "Physical Damage", "Физический урон":
			ensureWeapon(item).Physical = parseDamageRange(val)
		case "Elemental Damage", "Урон от стихий":
			ensureWeapon(item).Elemental = parseSummedDamageRanges(val)
		case "Chaos Damage", "Урон хаосом":
			ensureWeapon(item).Chaos = parseDamageRange(val)
		case "Critical Hit Chance", "Шанс критического попадания", "Шанс крит. попадания":
			ensureWeapon(item).CritChance = parseFirstFloat(val)
		case "Attacks per Second", "Атак в секунду":
			ensureWeapon(item).AttacksPer = parseFirstFloat(val)
		case "Waystone Tier", "Уровень путевого камня":
			item.Class = domain.ClassWaystone
			ensureWaystone(item).Tier = parseFirstInt(val)
		case "Area Level", "Уровень области":
			ensureWaystone(item).AreaLevel = parseFirstInt(val)
		case "Waystone Drop Chance", "Шанс выпадения путевого камня":
			ensureWaystone(item).DropChancePct = parsePctOrInt(val)
		case "Item Rarity", "Редкость предметов":
			ensureWaystone(item).ItemRarityPct = parsePctOrInt(val)
		case "Item Quantity", "Количество предметов":
			ensureWaystone(item).ItemQuantityPct = parsePctOrInt(val)
		case "Monster Pack Size", "Размер групп монстров":
			ensureWaystone(item).PackSizePct = parsePctOrInt(val)
		case "Monster Rarity":
			ensureWaystone(item).MonsterRarityPct = parsePctOrInt(val)
		case "Magic Monsters":
			ensureWaystone(item).MagicMonstersPct = parsePctOrInt(val)
		case "Rare Monsters":
			ensureWaystone(item).RareMonstersPct = parsePctOrInt(val)
		case "Revives Available", "Доступно возрождений":
			ensureWaystone(item).Revives = parseFirstInt(val)
		case "Delirium", "Делириум":
			ensureWaystone(item).DeliriumPct = parsePctOrInt(val)
		}
	}
	return sawILvl
}

func hasAdvancedHeader(lines []string) bool {
	for _, l := range lines {
		if strings.HasPrefix(l, "{") && strings.Contains(l, "Modifier") && strings.HasSuffix(l, "}") {
			return true
		}
	}
	return false
}

func hasModLine(lines []string) bool {
	for _, l := range lines {
		if reModTag.MatchString(l) || strings.HasPrefix(l, "+") || strings.Contains(l, "to ") ||
			strings.Contains(l, "increased ") || strings.Contains(l, "reduced ") ||
			strings.Contains(l, "Regenerate") || strings.Contains(l, "Adds ") {
			return true
		}
	}
	return false
}

func parseAdvancedMods(lines []string, item *domain.Item) {
	var curAffix domain.AffixKind
	var curName string
	var curTier int
	var curTags []string
	curKind := domain.ModExplicit

	for _, line := range lines {
		if m := reAdvHeader.FindStringSubmatch(line); m != nil {
			curKind = domain.ModExplicit
			curAffix = domain.AffixUnknown
			switch strings.ToLower(m[1]) {
			case "prefix":
				curAffix = domain.AffixPrefix
			case "suffix":
				curAffix = domain.AffixSuffix
			case "implicit":
				curKind = domain.ModImplicit
			case "enchant":
				curKind = domain.ModEnchant
			case "rune":
				curKind = domain.ModRune
			case "desecrated":
				curKind = domain.ModDesecrated
			case "master crafted":
				curKind = domain.ModCrafted
			case "sanctified":
				curKind = domain.ModSanctified
			}
			curName = m[2]
			curTier = 0
			if m[3] != "" {
				curTier, _ = strconv.Atoi(m[3])
			}
			curTags = nil
			if m[4] != "" {
				for tag := range strings.SplitSeq(m[4], ",") {
					t := strings.TrimSpace(tag)
					if t != "" {
						curTags = append(curTags, t)
					}
				}
			}
			continue
		}

		// Skip duplicate/flavor/state lines or standalone braces.
		if strings.HasPrefix(line, "{") || strings.HasPrefix(line, "(") ||
			line == "Unidentified" || line == "Corrupted" || line == "Mirrored" ||
			line == "Sanctified" || line == "Desecrated" {
			continue
		}
		if strings.HasPrefix(line, "Socketed ") {
			item.SocketedRunes = append(item.SocketedRunes, strings.TrimSpace(strings.TrimPrefix(line, "Socketed ")))
			continue
		}

		// Strip tier roll ranges (min-max) BEFORE extracting numeric values so
		// range bounds never pollute mod.Values or RollPercent calculations.
		ranges := reRollRange.FindAllStringSubmatch(line, -1)
		clean := line
		if len(ranges) > 0 {
			clean = strings.Join(strings.Fields(reRollRange.ReplaceAllString(line, "")), " ")
		}

		mod := buildMod(clean, curKind)
		mod.Affix = curAffix
		mod.AffixName = curName
		mod.Tier = curTier
		mod.Tags = append([]string(nil), curTags...)

		if len(ranges) > 0 {
			rMin, err1 := strconv.ParseFloat(ranges[0][1], 64)
			rMax, err2 := strconv.ParseFloat(ranges[0][2], 64)
			if err1 == nil && err2 == nil {
				mod.HasRange = true
				mod.RangeMin = rMin
				mod.RangeMax = rMax
				if rMax > rMin && len(mod.Values) > 0 {
					pct := (mod.Values[0] - rMin) / (rMax - rMin) * 100
					mod.RollPercent = math.Max(0, math.Min(100, pct))
				} else if rMax == rMin {
					mod.RollPercent = 100
				}
			}
		}

		item.Mods = append(item.Mods, mod)
	}
}

func parseSimpleMods(lines []string, item *domain.Item) {
	for _, line := range lines {
		if line == "Unidentified" || line == "Corrupted" || line == "Mirrored" || line == "Sanctified" || line == "Desecrated" ||
			line == "Неопознано" || line == "Осквернено" || line == "Отражено" || line == "Освящено" {
			continue
		}
		if strings.HasPrefix(line, "Socketed ") {
			item.SocketedRunes = append(item.SocketedRunes, strings.TrimSpace(strings.TrimPrefix(line, "Socketed ")))
			continue
		}
		kind := domain.ModExplicit
		clean := line
		if m := reModTag.FindStringSubmatch(line); m != nil {
			switch m[1] {
			case "implicit":
				kind = domain.ModImplicit
			case "enchant":
				kind = domain.ModEnchant
			case "rune":
				kind = domain.ModRune
			case "crafted":
				kind = domain.ModCrafted
			case "fractured":
				kind = domain.ModFractured
			case "desecrated":
				kind = domain.ModDesecrated
			case "sanctified":
				kind = domain.ModSanctified
			}
			clean = strings.TrimSpace(reModTag.ReplaceAllString(line, ""))
		}
		if clean == "" {
			continue
		}
		item.Mods = append(item.Mods, buildMod(clean, kind))
	}
}

func buildMod(clean string, kind domain.ModKind) domain.ItemMod {
	clean = strings.TrimSpace(reModTag.ReplaceAllString(clean, ""))
	tmpl, vals := NormalizeTemplate(clean)
	return domain.ItemMod{
		RawText:  clean,
		Template: tmpl,
		Kind:     kind,
		Values:   vals,
		Selected: kind == domain.ModExplicit || kind == domain.ModDesecrated || kind == domain.ModFractured,
	}
}

// NormalizeTemplate replaces numeric rolls with '#' placeholders and returns extracted values.
func NormalizeTemplate(text string) (string, []float64) {
	matches := reNumber.FindAllString(text, -1)
	vals := make([]float64, 0, len(matches))
	for _, m := range matches {
		v, err := strconv.ParseFloat(strings.TrimPrefix(m, "+"), 64)
		if err == nil {
			vals = append(vals, v)
		}
	}
	tmpl := reNumber.ReplaceAllStringFunc(text, func(m string) string {
		if strings.HasPrefix(m, "+") {
			return "+#"
		}
		return "#"
	})
	return strings.Join(strings.Fields(tmpl), " "), vals
}

func finalizeWeaponDPS(item *domain.Item) {
	if item.Weapon == nil || item.Weapon.AttacksPer <= 0 {
		return
	}
	w := item.Weapon
	w.PhysDPS = w.Physical.Average() * w.AttacksPer
	w.ElemDPS = w.Elemental.Average() * w.AttacksPer
	w.ChaosDPS = w.Chaos.Average() * w.AttacksPer
	w.TotalDPS = w.PhysDPS + w.ElemDPS + w.ChaosDPS

	// Project physical DPS to 20% quality if current quality is below 20.
	if w.PhysDPS > 0 && item.Quality < 20 {
		base := w.PhysDPS / (1.0 + float64(item.Quality)/100.0)
		w.NormPDPS20 = base * 1.20
	} else {
		w.NormPDPS20 = w.PhysDPS
	}
}

func ensureWeapon(item *domain.Item) *domain.WeaponStats {
	if item.Weapon == nil {
		item.Weapon = &domain.WeaponStats{}
	}
	return item.Weapon
}

func ensureArmour(item *domain.Item) *domain.ArmourStats {
	if item.Armour == nil {
		item.Armour = &domain.ArmourStats{}
	}
	return item.Armour
}

func ensureWaystone(item *domain.Item) *domain.WaystoneStats {
	if item.Waystone == nil {
		item.Waystone = &domain.WaystoneStats{}
	}
	return item.Waystone
}

func parseDamageRange(s string) domain.DamageRange {
	m := rePhysDmg.FindStringSubmatch(s)
	if m == nil {
		return domain.DamageRange{}
	}
	lo, _ := strconv.ParseFloat(m[1], 64)
	hi, _ := strconv.ParseFloat(m[2], 64)
	return domain.DamageRange{Min: lo, Max: hi}
}

func parseSummedDamageRanges(s string) domain.DamageRange {
	var total domain.DamageRange
	for part := range strings.SplitSeq(s, ",") {
		r := parseDamageRange(strings.TrimSpace(part))
		total.Min += r.Min
		total.Max += r.Max
	}
	return total
}

func parseFirstInt(s string) int {
	m := reFirstInt.FindStringSubmatch(s)
	if m == nil {
		return 0
	}
	v, _ := strconv.Atoi(m[1])
	return v
}

func parsePctOrInt(s string) int {
	if m := rePct.FindStringSubmatch(s); m != nil {
		v, _ := strconv.Atoi(m[1])
		return v
	}
	return parseFirstInt(s)
}

func parseFirstFloat(s string) float64 {
	m := reNumber.FindString(s)
	if m == "" {
		return 0
	}
	v, _ := strconv.ParseFloat(strings.TrimPrefix(m, "+"), 64)
	return v
}

func parseIntClean(s string) int {
	v, _ := strconv.Atoi(strings.ReplaceAll(s, ",", ""))
	return v
}
