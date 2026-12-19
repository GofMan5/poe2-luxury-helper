package poeninja

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

func TestClient_RealSchemaETagNotModified(t *testing.T) {
	var mu sync.Mutex
	seenETag := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == `"v1"` {
			mu.Lock()
			seenETag = true
			mu.Unlock()
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		_, _ = w.Write([]byte(`{
			"core": {
				"primary": "divine",
				"rates": {"exalted": 280, "chaos": 20},
				"items": [
					{"id": "divine", "name": "Divine Orb", "image": "https://example/div.webp"},
					{"id": "exalted", "name": "Exalted Orb", "image": "https://example/ex.webp"}
				]
			},
			"items": [
				{"id": "alch", "name": "Orb of Alchemy", "image": "https://example/alch.webp"}
			],
			"lines": [
				{"id": "alch", "primaryValue": 0.005, "volumePrimaryValue": 100, "sparkline": {"totalChange": -10, "data": [1, 2]}}
			]
		}`))
	}))
	defer srv.Close()

	c := NewClient("test-agent")
	c.baseURL = srv.URL

	snap, err := c.FetchSnapshot(context.Background(), "Conquerors of Wraeclast")
	require.NoError(t, err)
	assert.InDelta(t, 280.0, snap.Rates.ExaltPerDivine, 0.01)
	assert.InDelta(t, 20.0, snap.Rates.ChaosPerDivine, 0.01)
	alch, ok := snap.Lookup("Orb of Alchemy")
	require.True(t, ok)
	assert.InDelta(t, 1.4, alch.ExaltValue, 0.01)

	_, err = c.FetchSnapshot(context.Background(), "Conquerors of Wraeclast")
	assert.ErrorIs(t, err, domain.ErrNotModified)
	mu.Lock()
	assert.True(t, seenETag)
	mu.Unlock()
}
