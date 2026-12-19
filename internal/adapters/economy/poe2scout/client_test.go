package poe2scout

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchSnapshotLiveSchema(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/poe2/Leagues":
			_, _ = w.Write([]byte(`[{"Value":"Conquerors of Wraeclast","DivinePrice":280,"ChaosDivinePrice":20}]`))
		case strings.Contains(r.URL.Path, "Currencies/ByCategory"):
			if r.URL.Query().Get("category") == "" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if r.URL.Query().Get("category") == "currency" {
				_, _ = w.Write([]byte(`{"items":[{"apiId":"divine","text":"Divine Orb","currentPrice":20,"iconUrl":"https://img/div.png"}]}`))
				return
			}
			_, _ = w.Write([]byte(`[]`))
		case strings.Contains(r.URL.Path, "Uniques/ByCategory"):
			if r.URL.Query().Get("category") == "accessory" {
				_, _ = w.Write([]byte(`[{"name":"Headhunter","chaosValue":1000}]`))
				return
			}
			_, _ = w.Write([]byte(`{"items":[]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewClient("", "")
	c.baseURL = srv.URL
	snap, err := c.FetchSnapshot(context.Background(), "Conquerors of Wraeclast")
	if err != nil {
		t.Fatalf("FetchSnapshot failed: %v", err)
	}
	if snap.Rates.ExaltPerDivine != 280 || snap.Rates.ChaosPerDivine != 20 {
		t.Fatalf("unexpected rates: %+v", snap.Rates)
	}
	div, ok := snap.Lookup("Divine Orb")
	if !ok || div.DivineValue < 0.99 || div.DivineValue > 1.01 {
		t.Fatalf("unexpected divine lookup: ok=%v item=%+v", ok, div)
	}
	if _, ok := snap.Lookup("Headhunter"); !ok {
		t.Fatal("expected flat-array unique Headhunter")
	}

	// Empty server should return error.
	bad := httptest.NewServer(http.NotFoundHandler())
	defer bad.Close()
	c.baseURL = bad.URL
	if _, err := c.FetchSnapshot(context.Background(), "Empty"); err == nil {
		t.Fatal("expected error when poe2scout returns no data")
	}
}
