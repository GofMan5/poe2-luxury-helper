package statmatch_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gofman5/poe2-luxury-helper/internal/poe2/parser"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/statmatch"
)

func TestMatchItem_CoreAndPseudos(t *testing.T) {
	raw := `Item Class: Rings
Rarity: Rare
Test Band
Gold Ring
--------
Item Level: 70
--------
+20 to Strength
+28% to Fire Resistance
+35% to Cold Resistance
+12% to Lightning Resistance
+10% to all Elemental Resistances`

	item, err := parser.Parse(raw)
	require.NoError(t, err)

	statmatch.MatchItem(&item, statmatch.DefaultCoreIndex())
	for _, m := range item.Mods {
		assert.NotEmpty(t, m.StatID, "expected stat ID match for %q", m.RawText)
	}
	require.NotEmpty(t, item.PseudoMods)
	assert.Equal(t, "pseudo.pseudo_total_elemental_resistance", item.PseudoMods[0].ID)
	assert.InDelta(t, 105.0, item.PseudoMods[0].Value, 0.01) // 28+35+12+30
}
