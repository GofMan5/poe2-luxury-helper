// Package poe2scout fetches PoE2 economy snapshots from api.poe2scout.com (OpenAPI v1).
package poe2scout

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/valuation"
)

const defaultBaseURL = "https://api.poe2scout.com"

// Client fetches market snapshots from poe2scout.
type Client struct {
	baseURL    string
	realm      string
	userAgent  string
	httpClient *http.Client
}

// NewClient constructs a polite poe2scout API client.
func NewClient(realm, userAgent string) *Client {
	if strings.TrimSpace(realm) == "" {
		realm = "poe2"
	}
	if strings.TrimSpace(userAgent) == "" {
		userAgent = "POE2LuxuryHelper/0.1 (local)"
	}
	return &Client{
		baseURL:   defaultBaseURL,
		realm:     realm,
		userAgent: userAgent,
		httpClient: &http.Client{
			Timeout: 12 * time.Second,
		},
	}
}

// Name returns the economy source identifier.
func (c *Client) Name() string {
	return "poe2scout"
}

// FetchSnapshot queries poe2scout exchange & uniques endpoints for league.
func (c *Client) FetchSnapshot(ctx context.Context, league string) (*domain.EconomySnapshot, error) {
	snap := &domain.EconomySnapshot{
		League:    league,
		Rates:     valuation.DefaultRates(),
		Items:     make(map[string]domain.EconomyItem, 256),
		ByID:      make(map[string]domain.EconomyItem, 256),
		Sources:   []string{c.Name()},
		UpdatedAt: time.Now(),
	}

	escRealm := url.PathEscape(c.realm)
	escLeague := url.PathEscape(league)
	var fetchedAny bool

	// 1. Exchange snapshot / currencies by category.
	currURL := fmt.Sprintf("%s/%s/Leagues/%s/Currencies/ByCategory", c.baseURL, escRealm, escLeague)
	if body, err := c.get(ctx, currURL); err == nil {
		if n := decodeGenericItems(body, "Currency", c.Name(), snap); n > 0 {
			fetchedAny = true
		}
	}

	// 2. Uniques by category.
	uniqURL := fmt.Sprintf("%s/%s/Leagues/%s/Uniques/ByCategory", c.baseURL, escRealm, escLeague)
	if body, err := c.get(ctx, uniqURL); err == nil {
		if n := decodeGenericItems(body, "Unique", c.Name(), snap); n > 0 {
			fetchedAny = true
		}
	}

	if !fetchedAny {
		return nil, fmt.Errorf("poe2scout returned no data for league %q", league)
	}
	snap.Rates = valuation.NormalizeRates(snap.Rates)
	return snap, nil
}

func decodeGenericItems(body []byte, defaultCat, source string, snap *domain.EconomySnapshot) int {
	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		// Try flat array.
		var arr []map[string]any
		if err2 := json.Unmarshal(body, &arr); err2 != nil {
			return 0
		}
		return ingestSlice(arr, defaultCat, source, snap)
	}
	count := 0
	for k, v := range raw {
		if arr, ok := v.([]any); ok {
			maps := make([]map[string]any, 0, len(arr))
			for _, el := range arr {
				if m, ok2 := el.(map[string]any); ok2 {
					maps = append(maps, m)
				}
			}
			count += ingestSlice(maps, k, source, snap)
		}
	}
	return count
}

func ingestSlice(items []map[string]any, category, source string, snap *domain.EconomySnapshot) int {
	now := time.Now()
	n := 0
	for _, m := range items {
		name, _ := m["text"].(string)
		if name == "" {
			name, _ = m["name"].(string)
		}
		if name == "" {
			continue
		}
		id, _ := m["apiId"].(string)
		if id == "" {
			id = strings.ToLower(strings.ReplaceAll(name, " ", "-"))
		}
		price, _ := m["currentPrice"].(float64)
		if price <= 0 {
			price, _ = m["chaosValue"].(float64)
		}
		icon, _ := m["iconUrl"].(string)
		it := domain.EconomyItem{
			ID:         id,
			Name:       name,
			Category:   category,
			ChaosValue: price,
			IconURL:    icon,
			Source:     source,
			UpdatedAt:  now,
		}
		snap.Items[strings.ToLower(name)] = it
		snap.ByID[id] = it
		n++
	}
	return n
}

func (c *Client) get(ctx context.Context, endpoint string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("poe2scout status %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}
