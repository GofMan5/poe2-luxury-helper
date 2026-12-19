package trade2_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gofman5/poe2-luxury-helper/internal/adapters/trade2"
	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

func TestParseRuleHeader(t *testing.T) {
	rules := trade2.ParseRuleHeader("5:10:60,15:60:300")
	require.Len(t, rules, 2)
	assert.Equal(t, 5, rules[0].MaxHits)
	assert.Equal(t, 15, rules[1].MaxHits)

	// Negative limits/penalties or zero windows must be rejected.
	bad := trade2.ParseRuleHeader("-1:10:60,5:0:60,5:10:-5")
	assert.Empty(t, bad)
}

func TestRateLimiter_DualScopeNoDoubleCountAnd429(t *testing.T) {
	rl := trade2.NewRateLimiter(1)
	h := http.Header{}
	h.Set("X-Rate-Limit-Policy", "trade-search-request-limit")
	h.Set("X-Rate-Limit-Rules", "ip,account")
	h.Set("X-Rate-Limit-Ip", "5:10:60")
	h.Set("X-Rate-Limit-Ip-State", "2:10:0")
	h.Set("X-Rate-Limit-Account", "10:10:60")
	h.Set("X-Rate-Limit-Account-State", "2:10:0")

	rl.Observe("trade-search-request-limit", http.StatusOK, h)
	statuses := rl.Statuses()
	require.Len(t, statuses, 1)
	// Must be 2 (max deficit), NOT 4 (sum of ip + account).
	assert.Equal(t, 2, statuses[0].ActiveHits)
	assert.False(t, statuses[0].Throttled)

	h429 := http.Header{}
	h429.Set("X-Rate-Limit-Policy", "trade-search-request-limit")
	h429.Set("Retry-After", "30")
	rl.Observe("trade-search-request-limit", http.StatusTooManyRequests, h429)
	statuses = rl.Statuses()
	assert.True(t, statuses[0].Throttled)
}

func TestClient_FetchListingsChunksBy10(t *testing.T) {
	var calls atomic.Int32
	var maxIDsSeen atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		idPart := strings.TrimPrefix(r.URL.Path, "/api/trade2/fetch/")
		ids := strings.Split(idPart, ",")
		if int32(len(ids)) > maxIDsSeen.Load() {
			maxIDsSeen.Store(int32(len(ids)))
		}
		w.Header().Set("X-Rate-Limit-Policy", "trade-fetch-request-limit")
		w.Header().Set("X-Rate-Limit-Rules", "ip")
		w.Header().Set("X-Rate-Limit-Ip", "20:5:10")
		w.Header().Set("X-Rate-Limit-Ip-State", "1:5:0")
		_, _ = fmt.Fprintf(w, `{"result":[{"id":"%s","listing":{"indexed":"2026-12-19T12:00:00Z","price":{"amount":5,"currency":"exalted"},"account":{"name":"seller","online":{"status":"online"}}},"item":{"name":"Test","typeLine":"Ring","ilvl":70}}]}`, ids[0])
	}))
	defer srv.Close()

	client := trade2.NewClient("test-agent", trade2.NewRateLimiter(1), nil)
	client.SetBaseURL(srv.URL)

	ids := make([]string, 25)
	for i := range ids {
		ids[i] = fmt.Sprintf("id%d", i)
	}
	res, err := client.FetchListings(context.Background(), "q1", ids, domain.CurrencyRates{ChaosPerDivine: 30, ChaosPerExalt: 0.5, ExaltPerDivine: 60})
	require.NoError(t, err)
	assert.Equal(t, int32(3), calls.Load())
	assert.LessOrEqual(t, maxIDsSeen.Load(), int32(10))
	assert.Len(t, res, 3)
}
