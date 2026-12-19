package valuation_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/valuation"
)

func TestSummarize_TrimsOutliersAndFlagsPriceFix(t *testing.T) {
	rates := domain.CurrencyRates{ChaosPerDivine: 30, ChaosPerExalt: 0.5, ExaltPerDivine: 60}
	listings := []domain.TradeListing{
		{Price: domain.PriceAmount{Value: 1, Currency: "exalted"}},   // obvious price-fix outlier
		{Price: domain.PriceAmount{Value: 18, Currency: "exalted"}},
		{Price: domain.PriceAmount{Value: 20, Currency: "exalted"}},
		{Price: domain.PriceAmount{Value: 20, Currency: "exalted"}},
		{Price: domain.PriceAmount{Value: 22, Currency: "exalted"}},
		{Price: domain.PriceAmount{Value: 24, Currency: "exalted"}},
		{Price: domain.PriceAmount{Value: 200, Currency: "exalted"}}, // high outlier
	}

	stats := valuation.Summarize(listings, rates)
	require.NotNil(t, stats)
	assert.True(t, stats.PriceFixAlert)
	assert.Equal(t, 2, stats.OutliersCut)
	assert.InDelta(t, 20.0, stats.Median, 0.01)
	assert.Equal(t, "exalted", stats.Currency)
	assert.Equal(t, "1.50 div", valuation.FormatPrice(1.5, "divine"))
}
