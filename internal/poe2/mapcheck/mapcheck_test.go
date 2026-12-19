package mapcheck_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/mapcheck"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/parser"
)

func TestEvaluate_WaystoneHazards(t *testing.T) {
	raw := `Item Class: Waystones
Rarity: Rare
Doom Path
Waystone (Tier 14)
--------
Waystone Tier: 14
Waystone Drop Chance: +120%
--------
Item Level: 78
--------
Players are cursed with Temporal Chains
Area has patches of Chilled Ground
+45% increased Rarity of Items found`

	item, err := parser.Parse(raw)
	require.NoError(t, err)

	rep := mapcheck.Evaluate(item, nil, nil)
	assert.Equal(t, domain.SeverityDanger, rep.Overall)
	assert.Equal(t, 1, rep.DangerCount)
	assert.Equal(t, 1, rep.WarnCount)
	assert.Contains(t, rep.StashRegex, "!")
}
