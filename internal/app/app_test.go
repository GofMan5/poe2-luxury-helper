package app

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/gofman5/poe2-luxury-helper/internal/adapters/economy"
	"github.com/gofman5/poe2-luxury-helper/internal/domain"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/statmatch"
)

type memClip struct {
	mu   sync.Mutex
	text string
	err  error
}

func (m *memClip) ReadText() (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.text, m.err
}

func (m *memClip) WriteText(s string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	m.text = s
	return nil
}

type memSecrets struct{ data map[string]string }

func (m *memSecrets) Get(k string) (string, error) { return m.data[k], nil }
func (m *memSecrets) Set(k, v string) error        { m.data[k] = v; return nil }
func (m *memSecrets) Delete(k string) error        { delete(m.data, k); return nil }

type stubOverlay struct {
	mu     sync.Mutex
	snap   domain.OverlaySnapshot
	shown  map[domain.WidgetID]bool
	hidden int
	hub    bool
}

func (o *stubOverlay) ApplySnapshot(s domain.OverlaySnapshot) {
	o.mu.Lock()
	o.snap = s
	o.mu.Unlock()
}
func (o *stubOverlay) ShowWidget(id domain.WidgetID, _ bool) {
	o.mu.Lock()
	if o.shown == nil {
		o.shown = map[domain.WidgetID]bool{}
	}
	o.shown[id] = true
	o.mu.Unlock()
}
func (o *stubOverlay) HideWidget(id domain.WidgetID) {
	o.mu.Lock()
	delete(o.shown, id)
	o.mu.Unlock()
}
func (o *stubOverlay) HideAll() {
	o.mu.Lock()
	o.shown = map[domain.WidgetID]bool{}
	o.hidden++
	o.mu.Unlock()
}
func (o *stubOverlay) ToggleHub() {
	o.mu.Lock()
	o.hub = !o.hub
	o.mu.Unlock()
}
func (o *stubOverlay) Run(ctx context.Context) error { <-ctx.Done(); return nil }

type stubTrade struct {
	searchErr error
	leagues   []string
	listings  []domain.TradeListing
}

func (s stubTrade) FetchStats(context.Context) (*domain.StatIndex, error) {
	return statmatch.DefaultCoreIndex(), nil
}
func (s stubTrade) FetchLeagues(context.Context) ([]string, error) { return s.leagues, nil }
func (s stubTrade) Search(context.Context, string, []byte) (string, []string, int, error) {
	if s.searchErr != nil {
		return "", nil, 0, s.searchErr
	}
	return "q1", []string{"i1"}, 1, nil
}
func (s stubTrade) FetchListings(context.Context, string, []string, domain.CurrencyRates) ([]domain.TradeListing, error) {
	return s.listings, nil
}
func (s stubTrade) SearchURL(league, queryID string) string {
	return "https://www.pathofexile.com/trade2/search/poe2/" + league + "/" + queryID
}
func (s stubTrade) RateLimitStatuses() []domain.RateLimitStatus { return nil }

func newTestApp(t *testing.T) (*App, *memClip, *stubOverlay) {
	t.Helper()
	clip := &memClip{}
	ov := &stubOverlay{}
	cfg := DefaultConfig()
	logger := slog.New(slog.DiscardHandler)
	a := &App{
		cfg:     cfg,
		cfgPath: filepath.Join(t.TempDir(), "config.toml"),
		logger:  logger,
		secrets: &memSecrets{data: map[string]string{}},
		clip:    clip,
		eco:     economy.NewResolver(nil, logger),
		trade: stubTrade{
			leagues: []string{"Conquerors of Wraeclast"},
			listings: []domain.TradeListing{
				{ID: "i1", Price: domain.PriceAmount{Value: 10, Currency: "exalted"}, ExaltValue: 10, Status: "online"},
			},
		},
		overlay:    ov,
		bgCtx:      context.Background(),
		sendCopyFn: func(bool) error { return nil },
		cursorFn:   func() (int, int) { return 400, 300 },
		openURLFn:  func(string) error { return nil },
		detectFn:   func() domain.GameWindowState { return domain.GameWindowState{} },
		fgFn:       func() bool { return true },
	}
	a.statsIdx.Store(statmatch.DefaultCoreIndex())
	a.session.Store("")
	return a, clip, ov
}

func TestConfigRoundTripAndPresets(t *testing.T) {
	cfg := DefaultConfig()
	if !cfg.Hotkeys.OnlyInGame || cfg.Hotkeys.Preset != "wasd" || cfg.Overlay.Theme != "codex" {
		t.Fatalf("unexpected defaults: %+v %+v", cfg.Hotkeys, cfg.Overlay)
	}
	ApplyHotkeyPreset(&cfg, "classic")
	if cfg.Hotkeys.PriceCheck != "Ctrl+D" || cfg.Hotkeys.Wiki != "Alt+W" {
		t.Fatalf("classic preset mismatch: %+v", cfg.Hotkeys)
	}
	ApplyHotkeyPreset(&cfg, "wasd")
	if cfg.Hotkeys.PriceCheck != "Ctrl+E" || cfg.Hotkeys.Wiki != "Alt+Q" {
		t.Fatalf("wasd preset mismatch: %+v", cfg.Hotkeys)
	}

	p := filepath.Join(t.TempDir(), "cfg", "config.toml")
	cfg.Overlay.FontScale = 1.15
	cfg.Overlay.AccentColor = "#60a5fa"
	if err := SaveConfig(p, cfg); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}
	loaded, err := LoadConfig(p)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if loaded.Overlay.FontScale != 1.15 || loaded.Overlay.AccentColor != "#60a5fa" {
		t.Fatalf("round-trip mismatch: %+v", loaded.Overlay)
	}
}

func TestAppPriceCheckSettingsAndActions(t *testing.T) {
	a, clip, ov := newTestApp(t)
	rareText := `Item Class: Rings
Rarity: Rare
Doom Coil
Gold Ring
--------
Item Level: 78
--------
+72 to maximum Life
+35% to Fire Resistance
+30% to Cold Resistance
+28% to Lightning Resistance`
	clip.text = "keep-me"
	a.sendCopyFn = func(adv bool) error {
		if adv {
			_ = clip.WriteText(rareText)
		}
		return nil
	}

	a.handlePriceCheck(false)
	a.bgWG.Wait()

	if clip.text != "keep-me" {
		t.Fatalf("expected original clipboard restored, got %q", clip.text)
	}
	ov.mu.Lock()
	res := ov.snap.PriceResult
	shownPC := ov.shown[domain.WidgetPriceCheck]
	ov.mu.Unlock()
	if !shownPC || res == nil || res.Stats == nil || res.TotalFound != 1 {
		t.Fatalf("price check did not populate live result: shown=%v res=%+v", shownPC, res)
	}

	// Settings apply + persist to disk.
	a.applySettings(domain.OverlaySettingsUpdate{
		Theme:          "slate",
		AccentColor:    "#60a5fa",
		FontScale:      1.1,
		UIScale:        1.05,
		Opacity:        0.9,
		AutoHideOnBlur: true,
		CopyMode:       "manual",
		StatusOption:   "online",
		HotkeyPreset:   "classic",
		OnlyInGame:     true,
	})
	saved, err := LoadConfig(a.cfgPath)
	if err != nil || saved.Overlay.Theme != "slate" || saved.Hotkeys.PriceCheck != "Ctrl+D" || saved.ToS.CopyMode != "manual" {
		t.Fatalf("settings did not persist: err=%v cfg=%+v", err, saved)
	}

	// Chat command, copy, league change, DPAPI session, live search error path.
	a.state.LastWhisperFrom = "Alice"
	a.executeChatCommand(domain.ChatCommand{Command: "/invite @last"})
	if clip.text != "/invite Alice" {
		t.Fatalf("expected /invite Alice, got %q", clip.text)
	}
	a.copyWithToast("hello")
	if clip.text != "hello" {
		t.Fatalf("copyWithToast failed: %q", clip.text)
	}
	a.changeLeague("Standard")
	if a.state.League != "Standard" {
		t.Fatalf("changeLeague mismatch: %q", a.state.League)
	}
	if err := a.savePOESESSIDFromClipboard("short"); err == nil {
		t.Fatal("expected error for short POESESSID")
	}
	if err := a.savePOESESSIDFromClipboard("0123456789abcdef0123"); err != nil {
		t.Fatalf("savePOESESSID failed: %v", err)
	}

	// Trade search error populates ErrorText cleanly.
	a.trade = stubTrade{searchErr: errors.New("rate limited")}
	a.triggerLiveTradeSearch(res.Item, domain.TradeQueryOptions{League: "Standard"})
	a.bgWG.Wait()
	ov.mu.Lock()
	errText := ov.snap.PriceResult.ErrorText
	ov.mu.Unlock()
	if errText != "rate limited" {
		t.Fatalf("expected error text propagated, got %q", errText)
	}

	// Hotkey actions + zone event.
	a.handleHotkey(domain.ActionToggleWidgetHub)
	a.handleHotkey(domain.ActionPanicHide)
	a.handleLogEvent(context.Background(), domain.LogEvent{
		Kind:      domain.EventZoneEntered,
		ZoneName:  "Clearfell",
		Timestamp: time.Now(),
	})
	if a.state.CurrentZone != "Clearfell" {
		t.Fatalf("expected zone Clearfell, got %q", a.state.CurrentZone)
	}
	a.bgWG.Wait()
}
