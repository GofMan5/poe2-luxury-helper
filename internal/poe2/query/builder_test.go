package query_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/parser"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/query"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/statmatch"
)

func TestBuild_Trade2Payload(t *testing.T) {
	raw := `Item Class: Rings
Rarity: Rare
Test Band
Gold Ring
--------
Item Level: 75
--------
+40% to Cold Resistance`

	item, err := parser.Parse(raw)
	require.NoError(t, err)
	statmatch.MatchItem(&item, statmatch.DefaultCoreIndex())

	payload, err := query.Build(item, domain.TradeQueryOptions{
		League:          "Standard",
		StatusOption:    "securable",
		ModRangePercent: 10,
		UseItemLevel:    true,
	})
	require.NoError(t, err)

	var decoded query.SearchRequest
	require.NoError(t, json.Unmarshal(payload, &decoded))
	assert.Equal(t, "securable", decoded.Query.Status.Option)
	assert.Equal(t, "Gold Ring", decoded.Query.Type)
	require.Len(t, decoded.Query.Stats, 1)
	require.Len(t, decoded.Query.Stats[0].Filters, 1)
	assert.InDelta(t, 36.0, *decoded.Query.Stats[0].Filters[0].Value.Min, 0.01)
	assert.Contains(t, query.WikiURL(item), "poe2db.tw")
	assert.Contains(t, query.TradeSearchURL("Standard", "abc123"), "/trade2/search/poe2/Standard/abc123")
}
