package logparser_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/logparser"
)

func TestParseLine_Events(t *testing.T) {
	ev, ok := logparser.ParseLine(`2026/01/15 12:04:11 12345678 [INFO Client 1234] : You have entered The Clearfell Encampment.`)
	require.True(t, ok)
	assert.Equal(t, domain.EventZoneEntered, ev.Kind)
	assert.Equal(t, "The Clearfell Encampment", ev.ZoneName)

	ev, ok = logparser.ParseLine(`2026/06/04 15:12:40 99112233 [INFO Client 1234] @From Ange: Hi, I would like to buy your Gold Ring listed for 5 divine in Standard (stash tab "Trade"; position: left 1, top 2)`)
	require.True(t, ok)
	assert.Equal(t, domain.EventTradeWhisper, ev.Kind)
	assert.Equal(t, "Ange", ev.PlayerName)
	assert.Equal(t, "Gold Ring", ev.ItemName)
	assert.Equal(t, "5 divine", ev.PriceText)
	assert.Equal(t, "Trade", ev.TabInfo)

	// PoE2 EA quirk without "@From " prefix
	ev, ok = logparser.ParseLine(`2026/06/04 15:12:40 99112233 [INFO Client 1234] @ExileTwo: Hi, I'd like to buy your Divine Orb listed for 60 exalted in Standard`)
	require.True(t, ok)
	assert.Equal(t, domain.EventTradeWhisper, ev.Kind)
	assert.Equal(t, "ExileTwo", ev.PlayerName)

	_, ok = logparser.ParseLine(`2026/06/04 15:12:40 123 [INFO Client 1234] [SHADER] compiling...`)
	assert.False(t, ok)
}
