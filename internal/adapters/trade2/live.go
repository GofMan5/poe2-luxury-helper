package trade2

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coder/websocket"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

// LiveWatcher subscribes to a single api/trade2/live WebSocket query and batches
// incoming item IDs (max 10 per fetch) with debounce before invoking onMatch.
type LiveWatcher struct {
	client   *Client
	debounce time.Duration
	logger   *slog.Logger
	ratesFn  func() domain.CurrencyRates
}

// NewLiveWatcher constructs a Live Search WebSocket watcher.
func NewLiveWatcher(client *Client, debounce time.Duration, ratesFn func() domain.CurrencyRates, logger *slog.Logger) *LiveWatcher {
	if debounce <= 0 {
		debounce = 350 * time.Millisecond
	}
	return &LiveWatcher{
		client:   client,
		debounce: debounce,
		ratesFn:  ratesFn,
		logger:   logger,
	}
}

// Watch runs until ctx is cancelled, automatically reconnecting with jittered backoff.
func (w *LiveWatcher) Watch(ctx context.Context, cfg domain.LiveSearchConfig, onMatch func(domain.LiveSearchMatch)) {
	backoff := 2 * time.Second
	for {
		if ctx.Err() != nil {
			return
		}
		err := w.watchOnce(ctx, cfg, onMatch)
		if ctx.Err() != nil {
			return
		}
		w.logger.Warn("live search stream disconnected",
			slog.String("search", cfg.Name),
			slog.String("err", err.Error()),
		)
		jitter := time.Duration(rand.IntN(750)) * time.Millisecond //nolint:gosec // jitter does not need crypto randomness
		timer := time.NewTimer(backoff + jitter)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return
		case <-timer.C:
		}
		if backoff < 30*time.Second {
			backoff *= 2
		}
	}
}

func (w *LiveWatcher) watchOnce(ctx context.Context, cfg domain.LiveSearchConfig, onMatch func(domain.LiveSearchMatch)) error {
	wsBase := strings.Replace(w.client.baseURL, "https://", "wss://", 1)
	wsBase = strings.Replace(wsBase, "http://", "ws://", 1)
	wsURL := fmt.Sprintf("%s/api/trade2/live/poe2/%s/%s",
		wsBase,
		url.PathEscape(cfg.League),
		url.PathEscape(cfg.QueryID),
	)

	hdr := make(http.Header)
	hdr.Set("User-Agent", w.client.userAgent)
	hdr.Set("Origin", w.client.baseURL)
	if w.client.sessionFn != nil {
		if sid := strings.TrimSpace(w.client.sessionFn()); sid != "" {
			hdr.Set("Cookie", "POESESSID="+sid)
		}
	}

	conn, resp, err := websocket.Dial(ctx, wsURL, &websocket.DialOptions{HTTPHeader: hdr})
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if err != nil {
		return fmt.Errorf("dial live ws: %w", err)
	}
	defer func() {
		_ = conn.Close(websocket.StatusNormalClosure, "shutdown")
	}()

	idsCh := make(chan []string, 16)
	readErrCh := make(chan error, 1)
	go func() {
		for {
			_, data, rErr := conn.Read(ctx)
			if rErr != nil {
				readErrCh <- rErr
				return
			}
			var msg struct {
				New []string `json:"new"`
			}
			if json.Unmarshal(data, &msg) == nil && len(msg.New) > 0 {
				select {
				case idsCh <- msg.New:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	pending := make([]string, 0, MaxFetchChunk)
	timer := time.NewTimer(time.Hour)
	timer.Stop()
	defer timer.Stop()
	timerActive := false

	flush := func() {
		if len(pending) == 0 {
			return
		}
		batch := make([]string, len(pending))
		copy(batch, pending)
		pending = pending[:0]
		timerActive = false

		rates := domain.CurrencyRates{}
		if w.ratesFn != nil {
			rates = w.ratesFn()
		}
		listings, fErr := w.client.FetchListings(ctx, cfg.QueryID, batch, rates)
		if fErr != nil {
			w.logger.Warn("live search fetch failed",
				slog.String("search", cfg.Name),
				slog.String("err", fErr.Error()),
			)
			return
		}
		now := time.Now()
		for _, l := range listings {
			onMatch(domain.LiveSearchMatch{
				SearchName: cfg.Name,
				League:     cfg.League,
				QueryID:    cfg.QueryID,
				Listing:    l,
				ReceivedAt: now,
			})
		}
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-readErrCh:
			return err
		case ids := <-idsCh:
			pending = append(pending, ids...)
			if len(pending) >= MaxFetchChunk {
				flush()
				continue
			}
			if !timerActive {
				timer.Reset(w.debounce)
				timerActive = true
			}
		case <-timer.C:
			flush()
		}
	}
}
