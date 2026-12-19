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

func TestClient_ETagNotModifiedAndConcurrency(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"lines":[{"id":"divine","primaryValue":35}],"core":{"items":{"divine":{"name":"Divine Orb"}}}}`))
	}))
	defer srv.Close()

	c := NewClient("test-agent")
	c.baseURL = srv.URL

	snap, err := c.FetchSnapshot(context.Background(), "Standard")
	require.NoError(t, err)
	assert.InDelta(t, 35.0, snap.Rates.ChaosPerDivine, 0.01)

	_, err = c.FetchSnapshot(context.Background(), "Standard")
	assert.ErrorIs(t, err, domain.ErrNotModified)
	mu.Lock()
	assert.True(t, seenETag)
	mu.Unlock()
}
