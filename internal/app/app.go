package app

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/gofman5/poe2-luxury-helper/internal/adapters/economy"
	"github.com/gofman5/poe2-luxury-helper/internal/adapters/economy/poe2scout"
	"github.com/gofman5/poe2-luxury-helper/internal/adapters/economy/poeninja"
	"github.com/gofman5/poe2-luxury-helper/internal/adapters/input/clipboard"
	"github.com/gofman5/poe2-luxury-helper/internal/adapters/input/hotkey"
	"github.com/gofman5/poe2-luxury-helper/internal/adapters/input/logtail"
	ebitenov "github.com/gofman5/poe2-luxury-helper/internal/adapters/overlay/ebiten"
	"github.com/gofman5/poe2-luxury-helper/internal/adapters/platform/win32"
	"github.com/gofman5/poe2-luxury-helper/internal/adapters/secrets"
	"github.com/gofman5/poe2-luxury-helper/internal/adapters/store/sqlite"
	"github.com/gofman5/poe2-luxury-helper/internal/adapters/trade2"
	"github.com/gofman5/poe2-luxury-helper/internal/adapters/tray"
	"github.com/gofman5/poe2-luxury-helper/internal/adapters/updater"
	"github.com/gofman5/poe2-luxury-helper/internal/domain"
	"github.com/gofman5/poe2-luxury-helper/internal/obs"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/cheatsheets"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/mapcheck"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/parser"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/query"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/statmatch"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/valuation"
	"github.com/gofman5/poe2-luxury-helper/internal/version"
)

const secretPOESESSID = "poesessid"

// App coordinates all services, adapters, and background workers.
type App struct {
	cfg     domain.AppConfig
	cfgPath string
	logger  *slog.Logger
	store   domain.Store
	secrets domain.SecretStore
	clip    domain.Clipboard
	eco     *economy.Resolver
	trade   domain.TradeClient
	overlay domain.OverlayHost
	hkMgr   *hotkey.Manager

	statsIdx  atomic.Pointer[domain.StatIndex]
	session   atomic.Value // string
	searchSeq atomic.Uint64

	sendCopyFn func(advanced bool) error
	cursorFn   func() (int, int)
	openURLFn  func(string) error
	detectFn   func() domain.GameWindowState
	fgFn       func() bool

	mu    sync.Mutex
	state domain.OverlaySnapshot

	hotkeyCh chan domain.HotkeyAction
	logCh    chan domain.LogEvent
	cancel   context.CancelFunc
	bgCtx    context.Context
	bgWG     sync.WaitGroup
}

// SetConfigPath records the path used when saving Settings changes to disk.
func (a *App) SetConfigPath(path string) {
	a.mu.Lock()
	a.cfgPath = path
	a.mu.Unlock()
}

// New wires all components via manual constructor injection.
func New(ctx context.Context, cfg domain.AppConfig, logger *slog.Logger) (*App, error) {
	dataDir, err := DataDir()
	if err != nil {
		return nil, err
	}

	store, err := sqlite.Open(ctx, filepath.Join(dataDir, "poe2luxury.db"))
	if err != nil {
		return nil, fmt.Errorf("open store: %w", err)
	}

	sec, err := secrets.NewStore(dataDir)
	if err != nil {
		_ = store.Close()
		return nil, fmt.Errorf("open secret store: %w", err)
	}

	contact := strings.TrimSpace(cfg.General.ContactEmail)
	if contact == "" {
		contact = "local-user"
	}
	ua := fmt.Sprintf("POE2LuxuryHelper/0.1 (contact: %s)", contact)

	a := &App{
		cfg:        cfg,
		logger:     logger,
		store:      store,
		secrets:    sec,
		clip:       clipboard.New(),
		hotkeyCh:   make(chan domain.HotkeyAction, 8),
		logCh:      make(chan domain.LogEvent, 64),
		sendCopyFn: win32.SendSingleCopyShortcut,
		cursorFn:   win32.CursorPos,
		openURLFn:  win32.OpenURL,
		detectFn:   win32.DetectPoE2Window,
		fgFn:       win32.IsPoE2Foreground,
	}
	a.statsIdx.Store(statmatch.DefaultCoreIndex())
	a.session.Store("")

	if sid, sErr := sec.Get(secretPOESESSID); sErr == nil && sid != "" {
		a.session.Store(sid)
	}

	ninja := poeninja.NewClient(ua)
	scout := poe2scout.NewClient(cfg.General.Realm, ua)
	a.eco = economy.NewResolver(store, logger, ninja, scout)
	_ = a.eco.LoadCached(ctx, cfg.General.League)

	limiter := trade2.NewRateLimiter(1)
	a.trade = trade2.NewClient(ua, limiter, func() string {
		s, _ := a.session.Load().(string)
		return s
	})

	a.state = domain.OverlaySnapshot{
		League:         cfg.General.League,
		Language:       cfg.General.Language,
		StatusOption:   cfg.Trade.StatusOption,
		Theme:          cfg.Overlay.Theme,
		AccentColor:    cfg.Overlay.AccentColor,
		FontScale:      cfg.Overlay.FontScale,
		UIScale:        cfg.Overlay.UIScale,
		Opacity:        cfg.Overlay.Opacity,
		CopyMode:       cfg.ToS.CopyMode,
		ChatCopyOnly:   cfg.ToS.ChatCopyOnly,
		AutoHideOnBlur: cfg.Overlay.AutoHideOnBlur,
		HasPOESESSID:   a.hasSession(),
		Hotkeys:        hotkeySummary(cfg),
		Economy:        a.eco.Snapshot(),
		ChatCommands:   cfg.ChatCommands,
		CheatSheets:    cheatsheets.DefaultSheets(),
	}
	if hist, hErr := store.LoadTradeHistory(ctx, 10); hErr == nil {
		a.state.Whispers = hist
	}
	if layouts, lErr := store.LoadWidgetLayouts(ctx); lErr == nil && len(layouts) > 0 {
		a.state.Layouts = layouts
	}

	cb := domain.OverlayCallbacks{
		OnRunLiveSearch:      a.triggerLiveTradeSearch,
		OnCopyText:           a.copyWithToast,
		OnOpenURL:            a.openURL,
		OnExecuteChatCommand: a.executeChatCommand,
		OnSavePOESESSID:      a.savePOESESSIDFromClipboard,
		OnLeagueChange:       a.changeLeague,
		OnLayoutChange:       a.saveLayouts,
		OnSettingsChange:     a.applySettings,
		OnPanicHide:          func() { a.overlay.HideAll() },
		OnRefreshEconomy:     a.triggerEconomyRefresh,
		OnQuit: func() {
			a.mu.Lock()
			c := a.cancel
			a.mu.Unlock()
			if c != nil {
				c()
			}
		},
	}
	a.overlay = ebitenov.NewOverlayHost(ebitenov.StyleConfig{
		Theme:       cfg.Overlay.Theme,
		AccentColor: cfg.Overlay.AccentColor,
		FontScale:   cfg.Overlay.FontScale,
		UIScale:     cfg.Overlay.UIScale,
		Opacity:     cfg.Overlay.Opacity,
	}, cb)
	a.pushSnapshot()
	return a, nil
}

func hotkeySummary(cfg domain.AppConfig) domain.HotkeySummary {
	return domain.HotkeySummary{
		OnlyInGame:       cfg.Hotkeys.OnlyInGame,
		Preset:           cfg.Hotkeys.Preset,
		PriceCheck:       cfg.Hotkeys.PriceCheck,
		PriceCheckPinned: cfg.Hotkeys.PriceCheckPinned,
		Wiki:             cfg.Hotkeys.Wiki,
		WidgetHub:        cfg.Hotkeys.WidgetHub,
		Hideout:          cfg.Hotkeys.Hideout,
		CharSelect:       cfg.Hotkeys.CharSelect,
		PanicHide:        cfg.Hotkeys.PanicHide,
	}
}

func hotkeyBindings(cfg domain.AppConfig) []hotkey.Binding {
	return []hotkey.Binding{
		{Chord: cfg.Hotkeys.PriceCheck, Action: domain.ActionPriceCheck},
		{Chord: cfg.Hotkeys.PriceCheckPinned, Action: domain.ActionPriceCheckPinned},
		{Chord: cfg.Hotkeys.Wiki, Action: domain.ActionOpenWiki},
		{Chord: cfg.Hotkeys.WidgetHub, Action: domain.ActionToggleWidgetHub},
		{Chord: cfg.Hotkeys.Hideout, Action: domain.ActionHideout},
		{Chord: cfg.Hotkeys.CharSelect, Action: domain.ActionCharSelect},
		{Chord: cfg.Hotkeys.PanicHide, Action: domain.ActionPanicHide},
	}
}

// Run starts background workers, system tray, and the main-thread overlay window loop.
func (a *App) Run(parentCtx context.Context) error {
	ctx, cancel := context.WithCancel(parentCtx)
	defer cancel()
	a.mu.Lock()
	a.cancel = cancel
	a.bgCtx = ctx
	a.mu.Unlock()

	shutdownPprof := obs.StartPprof(a.cfg.Overlay.PprofAddr, a.logger)
	defer func() {
		cancel()
		done := make(chan struct{})
		go func() {
			a.bgWG.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(1500 * time.Millisecond):
		}
		shCtx, shCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer shCancel()
		_ = shutdownPprof(shCtx)
		_ = a.store.Close()
	}()

	g, gCtx := errgroup.WithContext(ctx)

	// 1. System tray (pure Go).
	g.Go(func() error {
		tray.Run(gCtx, a.logger, tray.Actions{
			OnToggleHub:      func() { a.overlay.ToggleHub() },
			OnRefreshEconomy: a.triggerEconomyRefresh,
			OnCheckUpdates:   func() { a.checkForUpdates(true) },
			OnPanicHide:      func() { a.overlay.HideAll() },
			OnQuit:           cancel,
		})
		return nil
	})

	// Non-blocking auto-update check (only runs on versioned release binaries).
	if !version.IsDev() {
		a.bgWG.Go(func() {
			t := time.NewTimer(15 * time.Second)
			defer t.Stop()
			select {
			case <-gCtx.Done():
				return
			case <-t.C:
				a.checkForUpdates(false)
			}
		})
	}

	// 2. Focus-gated hotkeys (only registered while PoE2 is foreground by default).
	hkMgr := hotkey.NewManager(a.hotkeyCh, a.logger).
		WithFocusCheck(a.fgFn).
		WithOnlyInGame(a.cfg.Hotkeys.OnlyInGame)
	a.mu.Lock()
	a.hkMgr = hkMgr
	bindings := hotkeyBindings(a.cfg)
	a.mu.Unlock()
	g.Go(func() error { return hkMgr.Start(gCtx, bindings) })

	// 3. Client.txt tailer (auto-detected if empty).
	logPath := strings.TrimSpace(a.cfg.General.ClientLogPath)
	if logPath == "" {
		win := a.detectFn()
		logPath = win32.AutoDetectClientLog(win.ExecutablePath)
	}
	tailer := logtail.NewTailer(logPath, a.logCh, a.logger)
	g.Go(func() error { return tailer.Run(gCtx) })

	// 4. Event dispatcher (hotkeys + Client.txt events).
	g.Go(func() error { return a.runEventLoop(gCtx) })

	// 5. Window watcher (foreground, DPI, Exclusive Fullscreen warning, hotkey focus gating).
	g.Go(func() error { return a.runWindowWatch(gCtx) })

	// 6. Background economy + trade2 stats sync.
	g.Go(func() error { return a.runEconomySync(gCtx) })

	// 7. Start enabled Live Search WebSocket watchers persisted in SQLite.
	if tc, ok := a.trade.(*trade2.Client); ok {
		if savedLive, lErr := a.store.LoadLiveSearches(gCtx); lErr == nil && len(savedLive) > 0 {
			debounce := time.Duration(max(100, a.cfg.Trade.LiveSearchDebounceMS)) * time.Millisecond
			watcher := trade2.NewLiveWatcher(tc, debounce, func() domain.CurrencyRates {
				return a.eco.Snapshot().Rates
			}, a.logger)
			for _, ls := range savedLive {
				if !ls.Enabled || ls.QueryID == "" {
					continue
				}
				cfg := ls
				g.Go(func() error {
					watcher.Watch(gCtx, cfg, a.handleLiveMatch)
					return nil
				})
			}
		}
	}

	// Run overlay on the main OS thread until cancelled/closed.
	ovErr := a.overlay.Run(gCtx)
	cancel()

	// Ensure background goroutines (notably systray OS message loops) cannot leave a zombie process.
	waitDone := make(chan error, 1)
	go func() {
		err := g.Wait()
		a.bgWG.Wait()
		waitDone <- err
	}()
	var waitErr error
	select {
	case waitErr = <-waitDone:
	case <-time.After(2 * time.Second):
		a.logger.Warn("shutdown timed out waiting for background worker; exiting cleanly")
	}
	if ovErr != nil {
		return ovErr
	}
	return waitErr
}

func (a *App) runEventLoop(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case act := <-a.hotkeyCh:
			a.handleHotkey(act)
		case ev := <-a.logCh:
			a.handleLogEvent(ctx, ev)
		}
	}
}

func (a *App) handleHotkey(act domain.HotkeyAction) {
	switch act {
	case domain.ActionToggleWidgetHub:
		a.overlay.ToggleHub()
	case domain.ActionPanicHide:
		a.overlay.HideAll()
	case domain.ActionHideout:
		a.executeChatCommand(domain.ChatCommand{Label: "Hideout", Command: "/hideout"})
	case domain.ActionCharSelect:
		a.executeChatCommand(domain.ChatCommand{Label: "Char Select", Command: "/exit"})
	case domain.ActionOpenWiki:
		if item, err := a.readItemFromCursor(); err == nil {
			a.openURL(query.WikiURL(item))
		}
	case domain.ActionPriceCheck:
		a.handlePriceCheck(false)
	case domain.ActionPriceCheckPinned:
		a.handlePriceCheck(true)
	}
}

func (a *App) handlePriceCheck(pinned bool) {
	item, err := a.readItemFromCursor()
	if err != nil {
		a.logger.Warn("price check could not read item", slog.String("err", err.Error()))
		a.addToast("warn", "Price Check", "Hover an item in PoE2 (or press Ctrl+C)")
		return
	}
	statmatch.MatchItem(&item, a.statsIdx.Load())

	snap := a.eco.Snapshot()
	cx, cy := a.cursorFn()

	a.mu.Lock()
	league := a.cfg.General.League
	statusOpt := a.cfg.Trade.StatusOption
	modRange := a.cfg.Trade.ModRangePercent
	dangerMods := a.cfg.MapCheck.DangerMods
	warnMods := a.cfg.MapCheck.WarnMods
	a.mu.Unlock()

	res := &domain.PriceCheckResult{
		Item:      item,
		WikiURL:   query.WikiURL(item),
		StatusOpt: statusOpt,
		FetchedAt: time.Now(),
	}
	if lm, ok := snap.Lookup(item.LookupKey()); ok {
		res.LocalMatch = &lm
	}

	var mapRep *domain.MapReport
	if item.Class == domain.ClassWaystone {
		mapRep = mapcheck.Evaluate(item, dangerMods, warnMods)
		res.MapReport = mapRep
	}

	a.mu.Lock()
	a.state.PriceResult = res
	a.state.MapReport = mapRep
	a.state.CursorX = cx
	a.state.CursorY = cy
	a.state.Economy = snap
	a.state.RateLimits = a.trade.RateLimitStatuses()
	a.mu.Unlock()
	a.pushSnapshot()

	a.overlay.ShowWidget(domain.WidgetPriceCheck, pinned)
	if mapRep != nil {
		a.overlay.ShowWidget(domain.WidgetMapCheck, false)
	}

	// Automatically run live trade2 search when there is no local economy cache hit.
	if res.LocalMatch == nil {
		a.triggerLiveTradeSearch(item, domain.TradeQueryOptions{
			League:          league,
			StatusOption:    statusOpt,
			ModRangePercent: modRange,
			UseWaystoneTier: item.Class == domain.ClassWaystone,
		})
	}
}

func (a *App) readItemFromCursor() (domain.Item, error) {
	prev, _ := a.clip.ReadText()
	a.mu.Lock()
	copyMode := a.cfg.ToS.CopyMode
	a.mu.Unlock()

	if strings.EqualFold(copyMode, "hotkey") && a.sendCopyFn != nil {
		// Try advanced copy (Ctrl+Alt+C) first for tier/roll ranges, then plain Ctrl+C.
		for _, advanced := range []bool{true, false} {
			if err := a.sendCopyFn(advanced); err != nil {
				a.logger.Warn("send copy shortcut failed", slog.Bool("advanced", advanced), slog.String("err", err.Error()))
				continue
			}
			for range 12 {
				time.Sleep(18 * time.Millisecond)
				cur, rErr := a.clip.ReadText()
				if rErr != nil || cur == "" || cur == prev {
					continue
				}
				item, parseErr := parser.Parse(cur)
				if prev != "" {
					_ = a.clip.WriteText(prev)
				}
				if parseErr != nil {
					return domain.Item{}, parseErr
				}
				a.logger.Info("item read via hotkey copy",
					slog.String("name", item.DisplayName()),
					slog.Bool("advanced", item.AdvancedCopied),
					slog.Int("mods", len(item.Mods)),
				)
				return item, nil
			}
		}
		a.logger.Debug("clipboard did not change after copy shortcut; falling back to existing clipboard")
	}

	raw, err := a.clip.ReadText()
	if err != nil {
		return domain.Item{}, err
	}
	item, parseErr := parser.Parse(raw)
	if parseErr != nil {
		firstLine, _, _ := strings.Cut(strings.TrimSpace(raw), "\n")
		if len([]rune(firstLine)) > 60 {
			firstLine = string([]rune(firstLine)[:60]) + "…"
		}
		a.logger.Warn("clipboard did not parse as PoE2 item",
			slog.Int("len", len(raw)),
			slog.String("first_line", firstLine),
		)
	}
	return item, parseErr
}

func (a *App) triggerLiveTradeSearch(item domain.Item, opts domain.TradeQueryOptions) {
	a.mu.Lock()
	bgCtx := a.bgCtx
	league := opts.League
	if league == "" {
		league = a.cfg.General.League
	}
	opts.League = league
	a.mu.Unlock()
	if bgCtx == nil || bgCtx.Err() != nil {
		return
	}

	payload, err := query.Build(item, opts)
	if err != nil {
		a.addToast("error", "Query Error", err.Error())
		return
	}

	seq := a.searchSeq.Add(1)

	a.mu.Lock()
	if a.state.PriceResult != nil {
		a.state.PriceResult.LoadingLive = true
		a.state.PriceResult.ErrorText = ""
	}
	a.mu.Unlock()
	a.pushSnapshot()

	a.bgWG.Go(func() {
		qCtx, cancel := context.WithTimeout(bgCtx, 15*time.Second)
		defer cancel()

		qID, ids, total, sErr := a.trade.Search(qCtx, opts.League, payload)
		if a.searchSeq.Load() != seq {
			return // stale response superseded by newer Ctrl+D check
		}
		if sErr != nil {
			a.mu.Lock()
			if a.state.PriceResult != nil && a.searchSeq.Load() == seq {
				a.state.PriceResult.LoadingLive = false
				a.state.PriceResult.ErrorText = sErr.Error()
			}
			a.state.RateLimits = a.trade.RateLimitStatuses()
			a.mu.Unlock()
			a.pushSnapshot()
			return
		}

		maxFetch := min(len(ids), a.cfg.Trade.MaxFetchItems)
		rates := a.eco.Snapshot().Rates
		listings, fErr := a.trade.FetchListings(qCtx, qID, ids[:maxFetch], rates)
		if a.searchSeq.Load() != seq {
			return // stale response superseded by newer Ctrl+D check
		}

		a.mu.Lock()
		if a.state.PriceResult != nil && a.searchSeq.Load() == seq {
			a.state.PriceResult.LoadingLive = false
			a.state.PriceResult.SearchID = qID
			a.state.PriceResult.SearchURL = a.trade.SearchURL(opts.League, qID)
			a.state.PriceResult.TotalFound = total
			a.state.PriceResult.Listings = listings
			a.state.PriceResult.Stats = valuation.Summarize(listings, rates)
			if fErr != nil {
				a.state.PriceResult.ErrorText = fErr.Error()
			}
		}
		a.state.RateLimits = a.trade.RateLimitStatuses()
		a.mu.Unlock()
		a.pushSnapshot()
	})
}

func (a *App) handleLiveMatch(m domain.LiveSearchMatch) {
	a.mu.Lock()
	a.state.LiveMatches = append([]domain.LiveSearchMatch{m}, a.state.LiveMatches...)
	if len(a.state.LiveMatches) > 20 {
		a.state.LiveMatches = a.state.LiveMatches[:20]
	}
	a.mu.Unlock()
	a.addToast("gold", "Live: "+m.SearchName,
		valuation.FormatPrice(m.Listing.Price.Value, m.Listing.Price.Currency)+" • "+m.Listing.ItemName)
	a.overlay.ShowWidget(domain.WidgetLiveFeed, true)
}

func (a *App) handleLogEvent(ctx context.Context, ev domain.LogEvent) {
	a.mu.Lock()
	switch ev.Kind {
	case domain.EventZoneEntered:
		a.state.CurrentZone = ev.ZoneName
		a.state.ZoneEnteredAt = ev.Timestamp.Unix()
		a.state.ZoneHistory = append([]string{ev.ZoneName}, a.state.ZoneHistory...)
		if len(a.state.ZoneHistory) > 10 {
			a.state.ZoneHistory = a.state.ZoneHistory[:10]
		}
	case domain.EventTradeWhisper:
		a.state.LastWhisperFrom = ev.PlayerName
		a.state.Whispers = append([]domain.LogEvent{ev}, a.state.Whispers...)
		if len(a.state.Whispers) > 15 {
			a.state.Whispers = a.state.Whispers[:15]
		}
		a.mu.Unlock()
		_ = a.store.AppendTradeHistory(ctx, ev)
		a.addToast("gold", "Trade: "+ev.PlayerName, ev.ItemName+" — "+ev.PriceText)
		if a.cfg.Overlay.ShowTradeWhispers {
			a.overlay.ShowWidget(domain.WidgetTradeWhisper, true)
		}
		return
	case domain.EventChatWhisper:
		a.state.LastWhisperFrom = ev.PlayerName
	}
	a.mu.Unlock()
	a.pushSnapshot()
}

func (a *App) runWindowWatch(ctx context.Context) error {
	// Fast 150ms poll so Alt+Tab immediately releases hotkeys and hides the overlay.
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()
	warnedFS := false
	var lastWS domain.GameWindowState
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			ws := a.detectFn()
			if a.hkMgr != nil {
				a.hkMgr.SetActive(ws.Found && ws.Foreground && !ws.Minimized)
			}
			if ws.ExclusiveFullscreen && !warnedFS {
				warnedFS = true
				a.addToast("warn", "Display Mode", "Switch PoE2 to Windowed Fullscreen for overlay")
			}
			if ws != lastWS {
				lastWS = ws
				a.mu.Lock()
				a.state.GameWindow = ws
				a.mu.Unlock()
				a.pushSnapshot()
			}
		}
	}
}

func (a *App) runEconomySync(ctx context.Context) error {
	// Auto-detect active PoE2 challenge league when configured as "auto".
	if strings.EqualFold(strings.TrimSpace(a.cfg.General.League), "auto") || strings.TrimSpace(a.cfg.General.League) == "" {
		if leagues, err := a.trade.FetchLeagues(ctx); err == nil && len(leagues) > 0 {
			selected := leagues[0]
			a.mu.Lock()
			a.cfg.General.League = selected
			a.state.League = selected
			a.mu.Unlock()
			a.pushSnapshot()
			a.logger.Info("auto-selected active PoE2 league", slog.String("league", selected))
		} else {
			a.mu.Lock()
			a.cfg.General.League = "Standard"
			a.state.League = "Standard"
			a.mu.Unlock()
		}
	}

	// Initial async warmup.
	a.syncEconomyOnce(ctx)
	if idx, err := a.trade.FetchStats(ctx); err == nil && idx != nil {
		a.statsIdx.Store(idx)
		a.logger.Info("loaded live trade2 stats index", slog.Int("entries", len(idx.Entries)))
		debug.FreeOSMemory()
	}

	interval := time.Duration(max(5, a.cfg.Trade.ScoutIntervalMinutes)) * time.Minute
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			a.syncEconomyOnce(ctx)
		}
	}
}

func (a *App) syncEconomyOnce(ctx context.Context) {
	a.mu.Lock()
	league := a.cfg.General.League
	a.mu.Unlock()
	snap, err := a.eco.Refresh(ctx, league)
	if err != nil {
		a.logger.Warn("economy refresh failed", slog.String("err", err.Error()))
		return
	}
	a.mu.Lock()
	a.state.Economy = snap
	a.mu.Unlock()
	a.pushSnapshot()
}

func (a *App) triggerEconomyRefresh() {
	a.mu.Lock()
	bgCtx := a.bgCtx
	a.mu.Unlock()
	if bgCtx == nil || bgCtx.Err() != nil {
		return
	}
	a.bgWG.Go(func() {
		ctx, cancel := context.WithTimeout(bgCtx, 25*time.Second)
		defer cancel()
		a.syncEconomyOnce(ctx)
		a.addToast("success", "Economy Updated", fmt.Sprintf("%d items cached", len(a.eco.Snapshot().Items)))
	})
}

func (a *App) checkForUpdates(manual bool) {
	a.mu.Lock()
	bgCtx := a.bgCtx
	a.mu.Unlock()
	if bgCtx == nil || bgCtx.Err() != nil {
		return
	}
	if version.IsDev() {
		if manual {
			a.addToast("info", "Updates", "Dev build — auto-update disabled")
		}
		return
	}
	ctx, cancel := context.WithTimeout(bgCtx, 30*time.Second)
	defer cancel()

	up, err := updater.New(version.RepoSlug, version.Version)
	if err != nil {
		a.logger.Warn("updater init failed", slog.String("err", err.Error()))
		if manual {
			a.addToast("error", "Update Error", err.Error())
		}
		return
	}
	rel, found, err := up.Check(ctx)
	if err != nil {
		a.logger.Warn("update check failed", slog.String("err", err.Error()))
		if manual {
			a.addToast("error", "Update Check Failed", err.Error())
		}
		return
	}
	if !found {
		if manual {
			a.addToast("success", "Up to date", "Version "+version.Version)
		}
		return
	}
	a.addToast("gold", "Updating to v"+rel.Version, "Verifying SHA-256 checksum...")
	if err := up.Apply(ctx, rel); err != nil {
		a.logger.Warn("auto-update failed", slog.String("err", err.Error()))
		a.addToast("error", "Update Failed", err.Error())
		return
	}
	a.addToast("success", "Updated to v"+rel.Version, "Restart overlay to finish")
}

func (a *App) executeChatCommand(cmd domain.ChatCommand) {
	text := cmd.Command
	a.mu.Lock()
	last := a.state.LastWhisperFrom
	a.mu.Unlock()
	if strings.Contains(text, "@last") {
		if last == "" {
			a.addToast("warn", "Chat Command", "No recent whisper player yet")
			return
		}
		text = strings.ReplaceAll(text, "@last", last)
	}
	_ = a.clip.WriteText(text)
	a.addToast("info", "Copied 1:1 Command", text)
}

func (a *App) copyWithToast(text string) {
	if err := a.clip.WriteText(text); err != nil {
		a.addToast("error", "Clipboard Error", err.Error())
		return
	}
	a.addToast("success", "Copied", text)
}

func (a *App) openURL(u string) {
	if err := a.openURLFn(u); err != nil {
		a.addToast("error", "Open URL Failed", err.Error())
	}
}

func (a *App) applySettings(upd domain.OverlaySettingsUpdate) {
	a.mu.Lock()
	if upd.Theme != "" {
		a.cfg.Overlay.Theme = upd.Theme
		a.state.Theme = upd.Theme
	}
	if upd.AccentColor != "" {
		a.cfg.Overlay.AccentColor = upd.AccentColor
		a.state.AccentColor = upd.AccentColor
	}
	if upd.FontScale >= 0.85 && upd.FontScale <= 1.40 {
		a.cfg.Overlay.FontScale = upd.FontScale
		a.state.FontScale = upd.FontScale
	}
	if upd.UIScale >= 0.85 && upd.UIScale <= 1.35 {
		a.cfg.Overlay.UIScale = upd.UIScale
		a.state.UIScale = upd.UIScale
	}
	if upd.Opacity >= 0.55 && upd.Opacity <= 1.0 {
		a.cfg.Overlay.Opacity = upd.Opacity
		a.state.Opacity = upd.Opacity
	}
	a.cfg.Overlay.AutoHideOnBlur = upd.AutoHideOnBlur
	a.state.AutoHideOnBlur = upd.AutoHideOnBlur
	if upd.CopyMode == "hotkey" || upd.CopyMode == "manual" {
		a.cfg.ToS.CopyMode = upd.CopyMode
		a.state.CopyMode = upd.CopyMode
	}
	if upd.StatusOption != "" {
		a.cfg.Trade.StatusOption = upd.StatusOption
		a.state.StatusOption = upd.StatusOption
	}
	hotkeyChanged := false
	if upd.HotkeyPreset != "" && upd.HotkeyPreset != a.cfg.Hotkeys.Preset {
		ApplyHotkeyPreset(&a.cfg, upd.HotkeyPreset)
		hotkeyChanged = true
	}
	if upd.OnlyInGame != a.cfg.Hotkeys.OnlyInGame {
		a.cfg.Hotkeys.OnlyInGame = upd.OnlyInGame
		hotkeyChanged = true
	}
	a.state.Hotkeys = hotkeySummary(a.cfg)
	hkMgr := a.hkMgr
	bindings := hotkeyBindings(a.cfg)
	onlyInGame := a.cfg.Hotkeys.OnlyInGame
	cfgCopy := a.cfg
	cfgPath := a.cfgPath
	a.mu.Unlock()

	if hotkeyChanged && hkMgr != nil {
		hkMgr.UpdateBindings(bindings, onlyInGame)
	}
	a.pushSnapshot()
	if cfgPath != "" {
		if err := SaveConfig(cfgPath, cfgCopy); err != nil {
			a.logger.Warn("failed to save config", slog.String("err", err.Error()))
		}
	}
}

func (a *App) savePOESESSIDFromClipboard(token string) error {
	if token == "" {
		raw, err := a.clip.ReadText()
		if err != nil {
			a.addToast("error", "DPAPI", "Failed reading clipboard")
			return err
		}
		token = strings.TrimSpace(raw)
	}
	if len(token) < 16 {
		a.addToast("warn", "DPAPI", "Clipboard does not look like a POESESSID")
		return fmt.Errorf("invalid session token length")
	}
	if err := a.secrets.Set(secretPOESESSID, token); err != nil {
		a.addToast("error", "DPAPI", "Failed encrypting POESESSID")
		return err
	}
	a.session.Store(token)
	a.mu.Lock()
	a.state.HasPOESESSID = true
	a.mu.Unlock()
	a.pushSnapshot()
	a.addToast("success", "Security", "POESESSID encrypted via Windows DPAPI")
	return nil
}

func (a *App) changeLeague(league string) {
	league = strings.TrimSpace(league)
	if league == "" {
		return
	}
	a.mu.Lock()
	a.cfg.General.League = league
	a.state.League = league
	a.mu.Unlock()
	a.pushSnapshot()
	a.triggerEconomyRefresh()
}

func (a *App) saveLayouts(layouts []domain.WidgetLayout) {
	a.mu.Lock()
	bgCtx := a.bgCtx
	a.mu.Unlock()
	if bgCtx == nil || bgCtx.Err() != nil {
		return
	}
	cloned := slices.Clone(layouts)
	a.bgWG.Go(func() {
		ctx, cancel := context.WithTimeout(bgCtx, 3*time.Second)
		defer cancel()
		_ = a.store.SaveWidgetLayouts(ctx, cloned)
	})
}

func (a *App) addToast(level, title, body string) {
	a.mu.Lock()
	now := time.Now()
	kept := make([]domain.ToastMessage, 0, min(len(a.state.Toasts)+1, 5))
	for _, t := range a.state.Toasts {
		if now.Sub(t.CreatedAt) < t.TTL {
			kept = append(kept, t)
		}
	}
	kept = append(kept, domain.ToastMessage{
		Level:     level,
		Title:     title,
		Body:      body,
		CreatedAt: now,
		TTL:       3500 * time.Millisecond,
	})
	if len(kept) > 4 {
		kept = kept[len(kept)-4:]
	}
	a.state.Toasts = kept
	a.mu.Unlock()
	a.pushSnapshot()
}

func (a *App) hasSession() bool {
	s, _ := a.session.Load().(string)
	return strings.TrimSpace(s) != ""
}

func (a *App) pushSnapshot() {
	a.mu.Lock()
	snap := a.state
	snap.Toasts = slices.Clone(a.state.Toasts)
	snap.Whispers = slices.Clone(a.state.Whispers)
	snap.LiveMatches = slices.Clone(a.state.LiveMatches)
	snap.ZoneHistory = slices.Clone(a.state.ZoneHistory)
	snap.RateLimits = slices.Clone(a.state.RateLimits)
	snap.Layouts = slices.Clone(a.state.Layouts)
	a.mu.Unlock()
	a.overlay.ApplySnapshot(snap)
}
