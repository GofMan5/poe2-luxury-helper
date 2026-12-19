package trade2

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

func TestClientEndpointsAndChunking(t *testing.T) {
	var fetchChunks atomic.Int32
	var sawCookie atomic.Bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.Header.Get("Cookie"), "POESESSID=abc123") {
			sawCookie.Store(true)
		}
		switch {
		case r.URL.Path == "/api/trade2/data/leagues":
			_, _ = w.Write([]byte(`{"result":[{"id":"Conquerors","realm":"poe2"},{"id":"PoE1","realm":"pc"}]}`))
		case r.URL.Path == "/api/trade2/data/stats":
			_, _ = w.Write([]byte(`{"result":[{"id":"explicit","label":"Explicit","entries":[{"id":"explicit.stat_1","text":"+# to maximum Life","type":"explicit"}]}]}`))
		case strings.HasPrefix(r.URL.Path, "/api/trade2/search/poe2/"):
			_, _ = w.Write([]byte(`{"id":"q123","result":["a","b"],"total":2}`))
		case strings.HasPrefix(r.URL.Path, "/api/trade2/fetch/"):
			fetchChunks.Add(1)
			idsPart := strings.TrimPrefix(r.URL.Path, "/api/trade2/fetch/")
			ids := strings.Split(idsPart, ",")
			if len(ids) > MaxFetchChunk {
				t.Errorf("fetch chunk exceeded %d: got %d", MaxFetchChunk, len(ids))
			}
			_, _ = w.Write([]byte(`{"result":[{"id":"a","listing":{"indexed":"2026-12-19T12:00:00Z","whisper":"hi","price":{"amount":5,"currency":"exalted"},"account":{"name":"seller","online":{"status":"online"}},"fee":10},"item":{"name":"","typeLine":"Gold Ring","ilvl":80}}]}`))
		case r.URL.Path == "/429":
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
		case r.URL.Path == "/401":
			w.WriteHeader(http.StatusUnauthorized)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	c := NewClient("test-ua", NewRateLimiter(1), func() string { return "abc123" })
	c.SetBaseURL(srv.URL)

	leagues, err := c.FetchLeagues(context.Background())
	if err != nil || len(leagues) != 1 || leagues[0] != "Conquerors" {
		t.Fatalf("unexpected leagues: %v err=%v", leagues, err)
	}
	idx, err := c.FetchStats(context.Background())
	if err != nil || len(idx.Entries) != 1 {
		t.Fatalf("unexpected stats: %+v err=%v", idx, err)
	}
	qID, ids, total, err := c.Search(context.Background(), "Conquerors", []byte(`{"query":{}}`))
	if err != nil || qID != "q123" || total != 2 || len(ids) != 2 {
		t.Fatalf("unexpected search: qID=%s ids=%v total=%d err=%v", qID, ids, total, err)
	}
	many := make([]string, 15)
	for i := range many {
		many[i] = fmt.Sprintf("id%d", i)
	}
	listings, err := c.FetchListings(context.Background(), qID, many, domain.CurrencyRates{ExaltPerDivine: 200, ChaosPerDivine: 20})
	if err != nil || len(listings) == 0 || fetchChunks.Load() != 2 {
		t.Fatalf("expected 2 fetch chunks, got %d err=%v", fetchChunks.Load(), err)
	}
	if listings[0].Status != "securable" {
		t.Fatalf("expected fee>0 listing marked securable, got %q", listings[0].Status)
	}
	if !sawCookie.Load() {
		t.Fatal("expected POESESSID cookie sent")
	}
	if u := c.SearchURL("Conquerors", qID); !strings.Contains(u, "q123") {
		t.Fatalf("unexpected search URL: %s", u)
	}
	if _, err := c.do(context.Background(), "test", http.MethodGet, "/429", nil); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited, got %v", err)
	}
	if _, err := c.do(context.Background(), "test", http.MethodGet, "/401", nil); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}
}
