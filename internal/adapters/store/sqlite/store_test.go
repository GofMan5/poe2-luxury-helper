package sqlite_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gofman5/poe2-luxury-helper/internal/adapters/store/sqlite"
	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

func TestStore_RoundTrip(t *testing.T) {
	ctx := context.Background()
	st, err := sqlite.Open(ctx, ":memory:")
	require.NoError(t, err)
	defer st.Close()

	snap := &domain.EconomySnapshot{
		League: "Standard",
		Rates:  domain.CurrencyRates{ChaosPerDivine: 32, ChaosPerExalt: 0.5, ExaltPerDivine: 64},
		Items: map[string]domain.EconomyItem{
			"divine orb": {ID: "divine", Name: "Divine Orb", ChaosValue: 32},
		},
		UpdatedAt: time.Now(),
	}
	require.NoError(t, st.SaveEconomySnapshot(ctx, snap))
	loaded, err := st.LoadEconomySnapshot(ctx, "Standard")
	require.NoError(t, err)
	require.NotNil(t, loaded)
	assert.InDelta(t, 32.0, loaded.Rates.ChaosPerDivine, 0.01)

	require.NoError(t, st.SaveHTTPCache(ctx, "ninja:curr", `"etag-1"`, []byte(`{}`)))
	etag, body, ok, err := st.LoadHTTPCache(ctx, "ninja:curr")
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, `"etag-1"`, etag)
	assert.Equal(t, `{}`, string(body))

	require.NoError(t, st.SaveWidgetLayouts(ctx, []domain.WidgetLayout{{ID: domain.WidgetEconomyBar, X: 42, Y: 18, Visible: true}}))
	layouts, err := st.LoadWidgetLayouts(ctx)
	require.NoError(t, err)
	require.Len(t, layouts, 1)
	assert.Equal(t, float32(42), layouts[0].X)

	require.NoError(t, st.AppendTradeHistory(ctx, domain.LogEvent{
		Timestamp:  time.Now(),
		Kind:       domain.EventTradeWhisper,
		Direction:  domain.DirIncoming,
		PlayerName: "Ange",
		ItemName:   "Gold Ring",
		PriceText:  "2 divine",
	}))
	hist, err := st.LoadTradeHistory(ctx, 10)
	require.NoError(t, err)
	require.Len(t, hist, 1)
	assert.Equal(t, "Ange", hist[0].PlayerName)
}
