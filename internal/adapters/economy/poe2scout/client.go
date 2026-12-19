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

	// 1. Pull accurate league exchange rates first.
	leaguesURL := fmt.Sprintf("%s/%s/Leagues", c.baseURL, escRealm)
	if body, err := c.get(ctx, leaguesURL); err == nil {
		var leagues []struct {
			Value            string  `json:"Value"`
			DivinePrice      float64 `json:"DivinePrice"`
			ChaosDivinePrice float64 `json:"ChaosDivinePrice"`
		}
		if json.Unmarshal(body, &leagues) == nil {
			for _, lg := range leagues {
				if strings.EqualFold(lg.Value, league) && lg.DivinePrice > 0 {
					snap.Rates.ExaltPerDivine = lg.DivinePrice
					if lg.ChaosDivinePrice > 0 {
						snap.Rates.ChaosPerDivine = lg.ChaosDivinePrice
						snap.Rates.ChaosPerExalt = lg.ChaosDivinePrice / lg.DivinePrice
					}
					fetchedAny = true
					break
				}
			}
		}
	}

	// 2. Fetch currencies using required ?category= parameter (OpenAPI v1).
	for _, cat := range []string{"currency", "fragments", "essences", "runes", "soulcores"} {
		currURL := fmt.Sprintf("%s/%s/Leagues/%s/Currencies/ByCategory?category=%s&perPage=100",
			c.baseURL, escRealm, escLeague, url.QueryEscape(cat))
		if body, err := c.get(ctx, currURL); err == nil {
			if n := decodeGenericItems(body, cat, c.Name(), snap); n > 0 {
				fetchedAny = true
			}
		}
	}

	// 3. Fetch unique categories via required ?category= parameter.
	for _, cat := range []string{"accessory", "armour", "flask", "jewel", "weapon"} {
		uniqURL := fmt.Sprintf("%s/%s/Leagues/%s/Uniques/ByCategory?category=%s&perPage=100",
			c.baseURL, escRealm, escLeague, url.QueryEscape(cat))
		if body, err := c.get(ctx, uniqURL); err == nil {
			if n := decodeGenericItems(body, cat, c.Name(), snap); n > 0 {
				fetchedAny = true
			}
		}
	}

	if !fetchedAny {
		return nil, fmt.Errorf("poe2scout returned no data for league %q", league)
	}
	snap.Rates = valuation.NormalizeRates(snap.Rates)
	for k, it := range snap.Items {
		it.ExaltValue = valuation.ToExalt(domain.PriceAmount{Value: it.ChaosValue, Currency: "chaos"}, snap.Rates)
		it.DivineValue = valuation.ToDivine(domain.PriceAmount{Value: it.ChaosValue, Currency: "chaos"}, snap.Rates)
		snap.Items[k] = it
		snap.ByID[it.ID] = it
	}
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
