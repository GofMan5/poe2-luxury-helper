// Package poeninja fetches Path of Exile 2 economy snapshots from poe.ninja with ETag support.
// Verified live against poe.ninja PoE2 API (2026-12-19):
//   - exchange/current/overview returns top-level items[] (with "image" URL), lines[], and core.{primary,rates}
//   - core.primary is typically "divine" with core.rates = {"exalted": X, "chaos": Y}
package poeninja

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/valuation"
)

const defaultBaseURL = "https://poe.ninja"

// Verified live HTTP 200 PoE2 exchange categories on poe.ninja.
var exchangeCategories = []string{
	"Currency",
	"Fragments",
	"Essences",
	"Runes",
	"SoulCores",
	"UncutGems",
	"Ritual",
	"Delirium",
	"Abyss",
	"Breach",
	"Expedition",
	"Idols",
	"LineageSupportGems",
}

// Client fetches PoE2 economy data from poe.ninja.
type Client struct {
	baseURL    string
	userAgent  string
	httpClient *http.Client
	etagMu     sync.RWMutex
	etags      map[string]string
}

// NewClient constructs a polite poe.ninja PoE2 API client.
func NewClient(userAgent string) *Client {
	if strings.TrimSpace(userAgent) == "" {
		userAgent = "POE2LuxuryHelper/0.0.1 (local)"
	}
	return &Client{
		baseURL:   defaultBaseURL,
		userAgent: userAgent,
		httpClient: &http.Client{
			Timeout: 12 * time.Second,
		},
		etags: make(map[string]string),
	}
}

// Name returns the economy source identifier.
func (c *Client) Name() string {
	return "poe.ninja"
}

// FetchSnapshot aggregates all live PoE2 exchange categories for league.
// Returns domain.ErrNotModified when all endpoints responded 304 Not Modified.
func (c *Client) FetchSnapshot(ctx context.Context, league string) (*domain.EconomySnapshot, error) {
	snap := &domain.EconomySnapshot{
		League:    league,
		Rates:     valuation.DefaultRates(),
		Items:     make(map[string]domain.EconomyItem, 512),
		ByID:      make(map[string]domain.EconomyItem, 512),
		Sources:   []string{c.Name()},
		UpdatedAt: time.Now(),
	}

	var fetchedAny bool
	var notModifiedAny bool
	for _, cat := range exchangeCategories {
		u := fmt.Sprintf("%s/poe2/api/economy/exchange/current/overview?league=%s&type=%s",
			c.baseURL, url.QueryEscape(league), url.QueryEscape(cat))
		items, rates, ok, err := c.fetchExchange(ctx, u, cat)
		if errors.Is(err, domain.ErrNotModified) {
			notModifiedAny = true
			continue
		}
		if err != nil || !ok {
			continue
		}
		fetchedAny = true
		if rates.ExaltPerDivine > 0 {
			snap.Rates.ExaltPerDivine = rates.ExaltPerDivine
		}
		if rates.ChaosPerDivine > 0 {
			snap.Rates.ChaosPerDivine = rates.ChaosPerDivine
		}
		if rates.ChaosPerExalt > 0 {
			snap.Rates.ChaosPerExalt = rates.ChaosPerExalt
		}
		for _, it := range items {
			key := strings.ToLower(it.Name)
			snap.Items[key] = it
			snap.ByID[it.ID] = it
		}
	}

	if !fetchedAny {
		if notModifiedAny {
			return nil, domain.ErrNotModified
		}
		return nil, fmt.Errorf("poe.ninja returned no economy categories for league %q", league)
	}

	snap.Rates = valuation.NormalizeRates(snap.Rates)

	// Ensure derived values are consistent for every item using finalized rates.
	for k, it := range snap.Items {
		if it.DivineValue > 0 {
			if it.ExaltValue <= 0 {
				it.ExaltValue = it.DivineValue * snap.Rates.ExaltPerDivine
			}
			if it.ChaosValue <= 0 {
				it.ChaosValue = it.DivineValue * snap.Rates.ChaosPerDivine
			}
		} else if it.ChaosValue > 0 {
			if it.ExaltValue <= 0 && snap.Rates.ChaosPerExalt > 0 {
				it.ExaltValue = it.ChaosValue / snap.Rates.ChaosPerExalt
			}
			if it.DivineValue <= 0 && snap.Rates.ChaosPerDivine > 0 {
				it.DivineValue = it.ChaosValue / snap.Rates.ChaosPerDivine
			}
		}
		snap.Items[k] = it
		snap.ByID[it.ID] = it
	}
	return snap, nil
}

type exchangeMetaItem struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Image    string `json:"image"`
	Category string `json:"category"`
}

func (c *Client) fetchExchange(ctx context.Context, endpoint, category string) ([]domain.EconomyItem, domain.CurrencyRates, bool, error) {
	body, err := c.get(ctx, endpoint)
	if err != nil {
		return nil, domain.CurrencyRates{}, false, err
	}
	if len(body) == 0 {
		return nil, domain.CurrencyRates{}, false, nil
	}

	var resp struct {
		Core struct {
			Primary string             `json:"primary"`
			Rates   map[string]float64 `json:"rates"`
			Items   []exchangeMetaItem `json:"items"`
		} `json:"core"`
		Items []exchangeMetaItem `json:"items"`
		Lines []struct {
			ID                 string  `json:"id"`
			PrimaryValue       float64 `json:"primaryValue"`
			VolumePrimaryValue float64 `json:"volumePrimaryValue"`
			Sparkline          struct {
				Data        []float64 `json:"data"`
				TotalChange float64   `json:"totalChange"`
			} `json:"sparkline"`
		} `json:"lines"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, domain.CurrencyRates{}, false, fmt.Errorf("decode poe.ninja exchange %s: %w", category, err)
	}

	// Build id -> metadata lookup from both core.items and top-level items[].
	meta := make(map[string]exchangeMetaItem, len(resp.Core.Items)+len(resp.Items))
	for _, it := range resp.Core.Items {
		meta[it.ID] = it
	}
	for _, it := range resp.Items {
		meta[it.ID] = it
	}

	var rates domain.CurrencyRates
	primaryIsDivine := strings.EqualFold(resp.Core.Primary, "divine")
	if primaryIsDivine {
		exPerDiv := resp.Core.Rates["exalted"]
		chPerDiv := resp.Core.Rates["chaos"]
		if exPerDiv > 0 {
			rates.ExaltPerDivine = exPerDiv
		}
		if chPerDiv > 0 {
			rates.ChaosPerDivine = chPerDiv
		}
		if exPerDiv > 0 && chPerDiv > 0 {
			rates.ChaosPerExalt = chPerDiv / exPerDiv
		}
	}

	now := time.Now()
	out := make([]domain.EconomyItem, 0, len(resp.Lines))
	for _, l := range resp.Lines {
		m := meta[l.ID]
		name := m.Name
		if name == "" {
			name = l.ID
		}
		it := domain.EconomyItem{
			ID:        l.ID,
			Name:      name,
			Category:  category,
			Volume:    l.VolumePrimaryValue,
			Change24h: l.Sparkline.TotalChange,
			Sparkline: l.Sparkline.Data,
			IconURL:   m.Image,
			Source:    c.Name(),
			UpdatedAt: now,
		}
		if primaryIsDivine {
			it.DivineValue = l.PrimaryValue
			if rates.ExaltPerDivine > 0 {
				it.ExaltValue = l.PrimaryValue * rates.ExaltPerDivine
			}
			if rates.ChaosPerDivine > 0 {
				it.ChaosValue = l.PrimaryValue * rates.ChaosPerDivine
			}
		} else {
			it.ChaosValue = l.PrimaryValue
		}
		out = append(out, it)
	}
	return out, rates, len(out) > 0, nil
}

func (c *Client) get(ctx context.Context, endpoint string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	c.etagMu.RLock()
	etag := c.etags[endpoint]
	c.etagMu.RUnlock()
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotModified {
		return nil, domain.ErrNotModified
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("poe.ninja status %d", resp.StatusCode)
	}
	if newETag := resp.Header.Get("ETag"); newETag != "" {
		c.etagMu.Lock()
		c.etags[endpoint] = newETag
		c.etagMu.Unlock()
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}
