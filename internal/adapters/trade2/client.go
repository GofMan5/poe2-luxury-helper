package trade2

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/query"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/statmatch"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/valuation"
)

const (
	// DefaultBaseURL is the official PoE2 web trade API root.
	DefaultBaseURL = "https://www.pathofexile.com"
	// MaxFetchChunk is GGG's strict maximum number of item IDs per /fetch request.
	MaxFetchChunk = 10
)

// ErrRateLimited indicates GGG returned HTTP 429 and Retry-After cooldown is active.
var ErrRateLimited = errors.New("trade2 api rate limited (429)")

// ErrUnauthorized indicates POESESSID is missing or expired (401/403).
var ErrUnauthorized = errors.New("trade2 api unauthorized or forbidden")

// Client implements domain.TradeClient for pathofexile.com/api/trade2.
type Client struct {
	baseURL    string
	userAgent  string
	httpClient *http.Client
	limiter    *RateLimiter
	sessionFn  func() string
}

// NewClient constructs a polite, rate-limited Trade2 API client.
func NewClient(userAgent string, limiter *RateLimiter, sessionFn func() string) *Client {
	if strings.TrimSpace(userAgent) == "" {
		userAgent = "POE2LuxuryHelper/0.1 (local)"
	}
	if limiter == nil {
		limiter = NewRateLimiter(1)
	}
	return &Client{
		baseURL:   DefaultBaseURL,
		userAgent: userAgent,
		httpClient: &http.Client{
			Timeout: 12 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        16,
				MaxIdleConnsPerHost: 8,
				IdleConnTimeout:     60 * time.Second,
			},
		},
		limiter:   limiter,
		sessionFn: sessionFn,
	}
}

// SetBaseURL overrides the API root (intended for httptest servers).
func (c *Client) SetBaseURL(u string) {
	c.baseURL = strings.TrimRight(u, "/")
}

// Limiter exposes the underlying adaptive limiter (shared with Live Search).
func (c *Client) Limiter() *RateLimiter {
	return c.limiter
}

// RateLimitStatuses reports current policy usage for the overlay HUD.
func (c *Client) RateLimitStatuses() []domain.RateLimitStatus {
	return c.limiter.Statuses()
}

// SearchURL builds the public browser link for a trade2 search ID.
func (c *Client) SearchURL(league, queryID string) string {
	return query.TradeSearchURL(league, queryID)
}

// FetchLeagues loads active PoE2 leagues from /api/trade2/data/leagues.
func (c *Client) FetchLeagues(ctx context.Context) ([]string, error) {
	body, err := c.do(ctx, "data", http.MethodGet, "/api/trade2/data/leagues", nil)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Result []struct {
			ID    string `json:"id"`
			Realm string `json:"realm"`
			Text  string `json:"text"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("decode trade2 leagues: %w", err)
	}
	leagues := make([]string, 0, len(resp.Result))
	for _, l := range resp.Result {
		if l.Realm == "" || strings.EqualFold(l.Realm, "poe2") {
			leagues = append(leagues, l.ID)
		}
	}
	return leagues, nil
}

// FetchStats downloads /api/trade2/data/stats and builds a fast domain.StatIndex.
func (c *Client) FetchStats(ctx context.Context) (*domain.StatIndex, error) {
	body, err := c.do(ctx, "data", http.MethodGet, "/api/trade2/data/stats", nil)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Result []struct {
			ID      string `json:"id"`
			Label   string `json:"label"`
			Entries []struct {
				ID   string `json:"id"`
				Text string `json:"text"`
				Type string `json:"type"`
			} `json:"entries"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("decode trade2 stats: %w", err)
	}
	entries := make([]domain.StatEntry, 0, 2048)
	for _, grp := range resp.Result {
		for _, e := range grp.Entries {
			entries = append(entries, domain.StatEntry{
				ID:       e.ID,
				Text:     e.Text,
				Type:     e.Type,
				Category: grp.Label,
			})
		}
	}
	return statmatch.BuildIndex("trade2-live", time.Now().Unix(), entries), nil
}

// Search executes POST /api/trade2/search/poe2/{league}.
func (c *Client) Search(ctx context.Context, league string, payload []byte) (string, []string, int, error) {
	path := "/api/trade2/search/poe2/" + url.PathEscape(league)
	body, err := c.do(ctx, "trade-search-request-limit", http.MethodPost, path, payload)
	if err != nil {
		return "", nil, 0, err
	}
	var resp struct {
		ID     string   `json:"id"`
		Result []string `json:"result"`
		Total  int      `json:"total"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return "", nil, 0, fmt.Errorf("decode trade2 search response: %w", err)
	}
	return resp.ID, resp.Result, resp.Total, nil
}

// FetchListings retrieves listing details in strict chunks of <= 10 IDs.
func (c *Client) FetchListings(ctx context.Context, queryID string, itemIDs []string, rates domain.CurrencyRates) ([]domain.TradeListing, error) {
	if len(itemIDs) == 0 {
		return nil, nil
	}
	rates = valuation.NormalizeRates(rates)
	out := make([]domain.TradeListing, 0, len(itemIDs))

	for start := 0; start < len(itemIDs); start += MaxFetchChunk {
		end := min(start+MaxFetchChunk, len(itemIDs))
		chunk := itemIDs[start:end]
		path := "/api/trade2/fetch/" + strings.Join(chunk, ",") + "?query=" + url.QueryEscape(queryID)
		body, err := c.do(ctx, "trade-fetch-request-limit", http.MethodGet, path, nil)
		if err != nil {
			return out, err
		}
		batch, err := decodeFetchResponse(body, rates)
		if err != nil {
			return out, err
		}
		out = append(out, batch...)
	}
	return out, nil
}

func decodeFetchResponse(body []byte, rates domain.CurrencyRates) ([]domain.TradeListing, error) {
	var resp struct {
		Result []struct {
			ID      string `json:"id"`
			Listing struct {
				Indexed      string `json:"indexed"`
				Whisper      string `json:"whisper"`
				WhisperToken string `json:"whisper_token"`
				Price        struct {
					Type     string  `json:"type"`
					Amount   float64 `json:"amount"`
					Currency string  `json:"currency"`
				} `json:"price"`
				Account struct {
					Name              string `json:"name"`
					LastCharacterName string `json:"lastCharacterName"`
					Online            *struct {
						Status string `json:"status"`
					} `json:"online"`
				} `json:"account"`
				Fee int `json:"fee"`
			} `json:"listing"`
			Item struct {
				Name         string   `json:"name"`
				TypeLine     string   `json:"typeLine"`
				Ilvl         int      `json:"ilvl"`
				Corrupted    bool     `json:"corrupted"`
				Icon         string   `json:"icon"`
				Note         string   `json:"note"`
				ExplicitMods []string `json:"explicitMods"`
			} `json:"item"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("decode trade2 fetch response: %w", err)
	}

	listings := make([]domain.TradeListing, 0, len(resp.Result))
	for _, r := range resp.Result {
		price := domain.PriceAmount{
			Value:    r.Listing.Price.Amount,
			Currency: r.Listing.Price.Currency,
		}
		name := strings.TrimSpace(r.Item.Name + " " + r.Item.TypeLine)
		status := "offline"
		if r.Listing.Account.Online != nil {
			if r.Listing.Account.Online.Status != "" {
				status = r.Listing.Account.Online.Status
			} else {
				status = "online"
			}
		}
		if r.Listing.Fee > 0 {
			// Async/merchant listings remain securable even when seller is offline.
			status = "securable"
		}
		idxTime, _ := time.Parse(time.RFC3339, r.Listing.Indexed)
		listings = append(listings, domain.TradeListing{
			ID:            r.ID,
			ItemName:      name,
			ItemLevel:     r.Item.Ilvl,
			Corrupted:     r.Item.Corrupted,
			Price:         price,
			ExaltValue:    valuation.ToExalt(price, rates),
			DivineValue:   valuation.ToDivine(price, rates),
			AccountName:   r.Listing.Account.Name,
			CharacterName: r.Listing.Account.LastCharacterName,
			IndexedAt:     idxTime,
			Status:        status,
			WhisperToken:  r.Listing.WhisperToken,
			WhisperText:   r.Listing.Whisper,
			IconURL:       r.Item.Icon,
			Note:          r.Item.Note,
			ExplicitMods:  r.Item.ExplicitMods,
		})
	}
	return listings, nil
}

func (c *Client) do(ctx context.Context, policy, method, path string, payload []byte) ([]byte, error) {
	if err := c.limiter.Wait(ctx, policy); err != nil {
		return nil, fmt.Errorf("trade2 rate wait (%s): %w", policy, err)
	}

	var bodyReader io.Reader
	if payload != nil {
		bodyReader = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("build trade2 request: %w", err)
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.sessionFn != nil {
		if sid := strings.TrimSpace(c.sessionFn()); sid != "" {
			req.Header.Set("Cookie", "POESESSID="+sid)
		}
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("trade2 request %s %s: %w", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()

	c.limiter.Observe(policy, resp.StatusCode, resp.Header)

	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("read trade2 body: %w", err)
	}

	switch resp.StatusCode {
	case http.StatusOK:
		return body, nil
	case http.StatusTooManyRequests:
		return nil, fmt.Errorf("%w: %s", ErrRateLimited, resp.Header.Get("Retry-After"))
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, fmt.Errorf("%w: status %d", ErrUnauthorized, resp.StatusCode)
	default:
		return nil, fmt.Errorf("trade2 unexpected status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
}
