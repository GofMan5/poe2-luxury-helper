package parser_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/parser"
)

func TestParse_RareRingSimple(t *testing.T) {
	raw := `Item Class: Rings
Rarity: Rare
Gale Grasp
Gold Ring
--------
Requirements:
Level: 54
--------
Item Level: 72
--------
Sockets: S
--------
+15 to Intelligence
+32 to maximum Mana
+28% to Fire Resistance
+35% to Cold Resistance
+12% to Lightning Resistance
Regenerate 4.2 Life per second`

	item, err := parser.Parse(raw)
	require.NoError(t, err)
	assert.Equal(t, domain.RarityRare, item.Rarity)
	assert.Equal(t, domain.ClassAccessory, item.Class)
	assert.Equal(t, "Gale Grasp", item.Name)
	assert.Equal(t, "Gold Ring", item.BaseType)
	assert.Equal(t, 72, item.ItemLevel)
	assert.Equal(t, 54, item.Requirements.Level)
	assert.Equal(t, 1, item.RuneSockets)
	require.Len(t, item.Mods, 6)
	assert.Equal(t, "+#% to Cold Resistance", item.Mods[3].Template)
	assert.Equal(t, []float64{35}, item.Mods[3].Values)
}

func TestParse_AdvancedCtrlAltC(t *testing.T) {
	raw := `Item Class: Body Armours
Rarity: Rare
Honour Mantle
Expert Altar Robe
--------
Quality: +20%
Energy Shield: 412
Spirit: 45
--------
Requirements:
Level: 78
Int: 158
--------
Item Level: 82
--------
{ Prefix Modifier "Resplendent" (Tier: 1) — Defences, Energy Shield }
+95(85-100) to maximum Energy Shield
{ Suffix Modifier "of the Yeti" (Tier: 2) — Elemental, Cold, Resistance }
+38(36-40)% to Cold Resistance
--------
Corrupted`

	item, err := parser.Parse(raw)
	require.NoError(t, err)
	assert.True(t, item.AdvancedCopied)
	assert.True(t, item.Corrupted)
	require.NotNil(t, item.Armour)
	assert.Equal(t, 412, item.Armour.EnergyShield)
	assert.Equal(t, 45, item.Armour.Spirit)
	require.Len(t, item.Mods, 2)

	assert.Equal(t, domain.AffixPrefix, item.Mods[0].Affix)
	assert.Equal(t, 1, item.Mods[0].Tier)
	assert.True(t, item.Mods[0].HasRange)
	assert.InDelta(t, 66.67, item.Mods[0].RollPercent, 0.2)

	assert.Equal(t, domain.AffixSuffix, item.Mods[1].Affix)
	assert.Equal(t, 2, item.Mods[1].Tier)
	assert.InDelta(t, 50.0, item.Mods[1].RollPercent, 0.1)

	p, s := item.ModCountByKind()
	assert.Equal(t, 1, p)
	assert.Equal(t, 1, s)
}

func TestParse_WeaponDPS(t *testing.T) {
	raw := `Item Class: Bows
Rarity: Rare
Storm Song
Dualstring Bow
--------
Quality: +10%
Physical Damage: 50-100
Elemental Damage: 20-40, 10-30
Critical Hit Chance: 8.50%
Attacks per Second: 1.50
--------
Item Level: 75`

	item, err := parser.Parse(raw)
	require.NoError(t, err)
	assert.Equal(t, domain.ClassWeapon, item.Class)
	require.NotNil(t, item.Weapon)
	assert.InDelta(t, 112.5, item.Weapon.PhysDPS, 0.01)
	assert.InDelta(t, 75.0, item.Weapon.ElemDPS, 0.01)
	assert.InDelta(t, 187.5, item.Weapon.TotalDPS, 0.01)
	assert.Greater(t, item.Weapon.NormPDPS20, item.Weapon.PhysDPS)
}

func TestParse_WaystoneAndCurrency(t *testing.T) {
	ws := `Item Class: Waystones
Rarity: Rare
Viper Trail
Waystone (Tier 15)
--------
Waystone Tier: 15
Area Level: 79
Waystone Drop Chance: +180%
Item Rarity: +65%
Monster Pack Size: +28%
Revives Available: 2
--------
Item Level: 80
--------
Monsters are cursed with Elemental Weakness
Players are cursed with Temporal Chains`

	item, err := parser.Parse(ws)
	require.NoError(t, err)
	assert.Equal(t, domain.ClassWaystone, item.Class)
	require.NotNil(t, item.Waystone)
	assert.Equal(t, 15, item.Waystone.Tier)
	assert.Equal(t, 180, item.Waystone.DropChancePct)
	assert.Equal(t, 2, item.Waystone.Revives)
	require.Len(t, item.Mods, 2)

	curr := `Item Class: Stackable Currency
Rarity: Currency
Divine Orb
--------
Stack Size: 3/10`

	cItem, err := parser.Parse(curr)
	require.NoError(t, err)
	assert.Equal(t, domain.RarityCurrency, cItem.Rarity)
	assert.Equal(t, "Divine Orb", cItem.BaseType)
	assert.Equal(t, 3, cItem.StackSize)
	assert.Equal(t, 10, cItem.StackMax)
}

func TestParse_Errors(t *testing.T) {
	_, err := parser.Parse("   \n ")
	assert.ErrorIs(t, err, parser.ErrEmptyClipboard)

	_, err = parser.Parse("just some random browser text")
	assert.ErrorIs(t, err, parser.ErrNotPoEItem)
}

func TestParse_AdvancedMultiRangeMod(t *testing.T) {
	raw := `Item Class: Rings
Rarity: Rare
Blaze Loop
Ruby Ring
--------
Item Level: 75
--------
{ Prefix Modifier "Flaring" (Tier: 2) — Damage, Elemental, Fire }
Adds 12(10-14) to 25(22-28) Fire Damage`

	item, err := parser.Parse(raw)
	require.NoError(t, err)
	require.Len(t, item.Mods, 1)
	assert.Equal(t, []float64{12, 25}, item.Mods[0].Values)
	assert.Equal(t, "Adds # to # Fire Damage", item.Mods[0].Template)
	assert.InDelta(t, 50.0, item.Mods[0].RollPercent, 0.1)
}

func TestParse_RussianPoE2Item(t *testing.T) {
	raw := `Класс предмета: Кольца
Редкость: Редкий
Вихрь бури
Золотое кольцо
--------
Требования:
Уровень: 54
--------
Уровень предмета: 72
--------
+75 к максимуму здоровья
+30% к сопротивлению огню
--------
Осквернено`

	item, err := parser.Parse(raw)
	require.NoError(t, err)
	assert.Equal(t, domain.RarityRare, item.Rarity)
	assert.Equal(t, domain.ClassAccessory, item.Class)
	assert.Equal(t, "Вихрь бури", item.Name)
	assert.Equal(t, "Золотое кольцо", item.BaseType)
	assert.Equal(t, 54, item.Requirements.Level)
	assert.Equal(t, 72, item.ItemLevel)
	assert.True(t, item.Corrupted)
	require.Len(t, item.Mods, 2)
}
