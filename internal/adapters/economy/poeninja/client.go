// Package poeninja fetches Path of Exile 2 economy snapshots from poe.ninja with ETag support.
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

var exchangeCategories = []string{
	"Currency",
	"Fragments",
	"Essences",
	"Runes",
	"SoulCores",
	"UncutGems",
}

var itemCategories = []string{
	"UniqueWeapon",
	"UniqueArmour",
	"UniqueAccessory",
	"UniqueFlask",
	"UniqueCharms",
	"UniqueJewel",
	"UniqueRelics",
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
		userAgent = "POE2LuxuryHelper/0.1 (local)"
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

// FetchSnapshot aggregates currency exchange and unique item categories for league.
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
		items, err := c.fetchExchange(ctx, u, cat)
		if errors.Is(err, domain.ErrNotModified) {
			notModifiedAny = true
			continue
		}
		if err != nil || len(items) == 0 {
			continue
		}
		fetchedAny = true
		for _, it := range items {
			key := strings.ToLower(it.Name)
			snap.Items[key] = it
			snap.ByID[it.ID] = it
			switch key {
			case "divine orb":
				if it.ChaosValue > 0 {
					snap.Rates.ChaosPerDivine = it.ChaosValue
				}
			case "exalted orb":
				if it.ChaosValue > 0 {
					snap.Rates.ChaosPerExalt = it.ChaosValue
				}
			case "orb of alchemy":
				if it.ChaosValue > 0 {
					snap.Rates.ChaosPerAlchemy = it.ChaosValue
				}
			case "regal orb":
				if it.ChaosValue > 0 {
					snap.Rates.ChaosPerRegal = it.ChaosValue
				}
			}
		}
	}

	snap.Rates = valuation.NormalizeRates(snap.Rates)

	for _, cat := range itemCategories {
		u := fmt.Sprintf("%s/poe2/api/economy/stash/current/item/overview?league=%s&type=%s",
			c.baseURL, url.QueryEscape(league), url.QueryEscape(cat))
		items, err := c.fetchStashItems(ctx, u, cat)
		if errors.Is(err, domain.ErrNotModified) {
			notModifiedAny = true
			continue
		}
		if err != nil || len(items) == 0 {
			continue
		}
		fetchedAny = true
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

	// Fill derived exalt/divine values once rates are finalized.
	for k, it := range snap.Items {
		if it.ExaltValue <= 0 && it.ChaosValue > 0 && snap.Rates.ChaosPerExalt > 0 {
			it.ExaltValue = it.ChaosValue / snap.Rates.ChaosPerExalt
		}
		if it.DivineValue <= 0 && it.ChaosValue > 0 && snap.Rates.ChaosPerDivine > 0 {
			it.DivineValue = it.ChaosValue / snap.Rates.ChaosPerDivine
		}
		snap.Items[k] = it
		snap.ByID[it.ID] = it
	}
	return snap, nil
}

func (c *Client) fetchExchange(ctx context.Context, endpoint, category string) ([]domain.EconomyItem, error) {
	body, err := c.get(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	if len(body) == 0 {
		return nil, nil
	}
	var resp struct {
		Lines []struct {
			ID                 string  `json:"id"`
			PrimaryValue       float64 `json:"primaryValue"`
			VolumePrimaryValue float64 `json:"volumePrimaryValue"`
			Sparkline          struct {
				Data        []float64 `json:"data"`
				TotalChange float64   `json:"totalChange"`
			} `json:"sparkline"`
		} `json:"lines"`
		Core struct {
			Items map[string]struct {
				Name string `json:"name"`
				Icon string `json:"icon"`
			} `json:"items"`
		} `json:"core"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("decode poe.ninja exchange %s: %w", category, err)
	}
	now := time.Now()
	out := make([]domain.EconomyItem, 0, len(resp.Lines))
	for _, l := range resp.Lines {
		meta := resp.Core.Items[l.ID]
		name := meta.Name
		if name == "" {
			name = l.ID
		}
		out = append(out, domain.EconomyItem{
			ID:         l.ID,
			Name:       name,
			Category:   category,
			ChaosValue: l.PrimaryValue,
			Volume:     l.VolumePrimaryValue,
			Change24h:  l.Sparkline.TotalChange,
			Sparkline:  l.Sparkline.Data,
			IconURL:    meta.Icon,
			Source:     c.Name(),
			UpdatedAt:  now,
		})
	}
	return out, nil
}

func (c *Client) fetchStashItems(ctx context.Context, endpoint, category string) ([]domain.EconomyItem, error) {
	body, err := c.get(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	if len(body) == 0 {
		return nil, nil
	}
	var resp struct {
		Lines []struct {
			ID           int     `json:"id"`
			Name         string  `json:"name"`
			BaseType     string  `json:"baseType"`
			ChaosValue   float64 `json:"chaosValue"`
			ExaltedValue float64 `json:"exaltedValue"`
			DivineValue  float64 `json:"divineValue"`
			ListingCount float64 `json:"listingCount"`
			Icon         string  `json:"icon"`
			Sparkline    struct {
				Data        []float64 `json:"data"`
				TotalChange float64   `json:"totalChange"`
			} `json:"sparkline"`
		} `json:"lines"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("decode poe.ninja stash %s: %w", category, err)
	}
	now := time.Now()
	out := make([]domain.EconomyItem, 0, len(resp.Lines))
	for _, l := range resp.Lines {
		if l.Name == "" {
			continue
		}
		out = append(out, domain.EconomyItem{
			ID:          fmt.Sprintf("ninja-%d", l.ID),
			Name:        l.Name,
			BaseType:    l.BaseType,
			Category:    category,
			ChaosValue:  l.ChaosValue,
			ExaltValue:  l.ExaltedValue,
			DivineValue: l.DivineValue,
			Volume:      l.ListingCount,
			Change24h:   l.Sparkline.TotalChange,
			Sparkline:   l.Sparkline.Data,
			IconURL:     l.Icon,
			Source:      c.Name(),
			UpdatedAt:   now,
		})
	}
	return out, nil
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
