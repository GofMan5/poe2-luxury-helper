package ebiten

import (
	"context"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/gofman5/poe2-luxury-helper/internal/adapters/platform/win32"
	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

const windowTitle = "POE2 Luxury Overlay"

// OverlayHost implements domain.OverlayHost using transparent click-through Ebitengine v2.
type OverlayHost struct {
	mu           sync.RWMutex
	snap         domain.OverlaySnapshot
	layouts      map[domain.WidgetID]domain.WidgetLayout
	modOverrides map[int]bool
	lastItemRaw  string

	theme     *Theme
	cb        domain.OverlayCallbacks
	statusOpt string
	sheetIdx  int

	watchRunning   bool
	watchStarted   time.Time
	watchElapsed   time.Duration
	allowOnDesktop bool // set briefly when user explicitly clicks Tray icon while unfocused

	hwnd        atomic.Uintptr
	passthrough bool
	hiddenOS    bool
	prevLMB     bool
	styleTicks  int
	screenW     int
	screenH     int
	hits        []hitButton
	drags       []dragRegion
	activeRects []rectF
	draggingID  domain.WidgetID
	dragOffsetX float32
	dragOffsetY float32
	ctx         context.Context
	layoutsInit bool
}

// NewOverlayHost constructs the Ebitengine overlay host with clean, minimal default layouts.
func NewOverlayHost(style StyleConfig, cb domain.OverlayCallbacks) *OverlayHost {
	sw, sh := win32.PrimaryScreenSize()
	sw, sh = win32.OverlayWindowBounds(sw, sh)
	return &OverlayHost{
		layouts:      defaultLayouts(sw, sh),
		modOverrides: map[int]bool{},
		theme:        NewThemeWithStyle(style),
		cb:           cb,
		passthrough:  true,
		screenW:      sw,
		screenH:      sh,
	}
}

func defaultLayouts(sw, _ int) map[domain.WidgetID]domain.WidgetLayout {
	return map[domain.WidgetID]domain.WidgetLayout{
		domain.WidgetEconomyBar:   {ID: domain.WidgetEconomyBar, X: 16, Y: 14, Visible: true, Pinned: true, ZOrder: 1},
		domain.WidgetPriceCheck:   {ID: domain.WidgetPriceCheck, X: float32(sw/2 - 220), Y: 120, Visible: false, Pinned: false, ZOrder: 20},
		domain.WidgetMapCheck:     {ID: domain.WidgetMapCheck, X: float32(sw - 360), Y: 80, Visible: false, Pinned: false, ZOrder: 15},
		domain.WidgetTradeWhisper: {ID: domain.WidgetTradeWhisper, X: 16, Y: 56, Visible: false, Pinned: true, ZOrder: 10},
		domain.WidgetLiveFeed:     {ID: domain.WidgetLiveFeed, X: float32(sw - 360), Y: 360, Visible: false, Pinned: true, ZOrder: 10},
		domain.WidgetStopwatch:    {ID: domain.WidgetStopwatch, X: 16, Y: 280, Visible: false, Pinned: true, ZOrder: 8},
		domain.WidgetStashRegex:   {ID: domain.WidgetStashRegex, X: 16, Y: 390, Visible: false, Pinned: true, ZOrder: 9},
		domain.WidgetChatCommands: {ID: domain.WidgetChatCommands, X: 16, Y: 520, Visible: false, Pinned: true, ZOrder: 9},
		domain.WidgetCheatSheet:   {ID: domain.WidgetCheatSheet, X: float32(sw/2 - 190), Y: 160, Visible: false, Pinned: true, ZOrder: 18},
		domain.WidgetHub:          {ID: domain.WidgetHub, X: float32(sw/2 - 150), Y: 150, Visible: false, Pinned: true, ZOrder: 30},
		domain.WidgetSettings:     {ID: domain.WidgetSettings, X: float32(sw/2 - 185), Y: 140, Visible: false, Pinned: true, ZOrder: 28},
	}
}

// ApplySnapshot pushes an immutable snapshot from the app layer.
func (h *OverlayHost) ApplySnapshot(snap domain.OverlaySnapshot) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if snap.PriceResult != nil && snap.PriceResult.Item.RawText != h.lastItemRaw {
		h.lastItemRaw = snap.PriceResult.Item.RawText
		h.modOverrides = map[int]bool{}
		// Position price-check card neatly near cursor, clamped inside screen.
		if l, ok := h.layouts[domain.WidgetPriceCheck]; ok && !l.Pinned {
			cardW := h.theme.S(430)
			cardH := h.theme.S(420)
			cx := float32(snap.CursorX + 20)
			cy := float32(snap.CursorY - 40)
			if cx+cardW > float32(h.screenW-16) {
				cx = float32(snap.CursorX) - cardW - 20
			}
			cx = max(16, min(float32(h.screenW)-cardW-16, cx))
			cy = max(16, min(float32(h.screenH)-cardH-16, cy))
			l.X, l.Y = cx, cy
			h.layouts[domain.WidgetPriceCheck] = l
		}
	}
	if len(snap.Layouts) > 0 && !h.layoutsInit {
		for _, saved := range snap.Layouts {
			if saved.ID != "" {
				saved.X = max(0, min(float32(h.screenW-80), saved.X))
				saved.Y = max(0, min(float32(h.screenH-40), saved.Y))
				h.layouts[saved.ID] = saved
			}
		}
		h.layoutsInit = true
	}
	if snap.GameWindow.Foreground {
		h.allowOnDesktop = false
	}
	h.snap = snap
	if h.statusOpt == "" && snap.StatusOption != "" {
		h.statusOpt = snap.StatusOption
	}
	if h.theme != nil && (snap.Theme != "" || snap.AccentColor != "" || snap.FontScale > 0 || snap.UIScale > 0 || snap.Opacity > 0) {
		want := ClampStyle(StyleConfig{
			Theme:       snap.Theme,
			AccentColor: snap.AccentColor,
			FontScale:   snap.FontScale,
			UIScale:     snap.UIScale,
			Opacity:     snap.Opacity,
		})
		if want != h.theme.Style {
			h.theme.ApplyStyle(want)
		}
	}
}

// ShowWidget makes a widget visible and optionally pinned.
func (h *OverlayHost) ShowWidget(id domain.WidgetID, pinned bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	l := h.layouts[id]
	l.ID = id
	l.Visible = true
	l.Pinned = pinned
	h.layouts[id] = l
}

// HideWidget hides a widget.
func (h *OverlayHost) HideWidget(id domain.WidgetID) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if l, ok := h.layouts[id]; ok {
		l.Visible = false
		h.layouts[id] = l
	}
	if !h.layouts[domain.WidgetHub].Visible && !h.layouts[domain.WidgetSettings].Visible {
		h.allowOnDesktop = false
	}
}

// HideAll hides all overlay widgets immediately (panic hotkey).
func (h *OverlayHost) HideAll() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, l := range h.layouts {
		l.Visible = false
		h.layouts[id] = l
	}
	h.allowOnDesktop = false
}

// ToggleHub toggles the Shift+Space Widget Hub (also reachable from system tray on desktop).
func (h *OverlayHost) ToggleHub() {
	h.mu.Lock()
	defer h.mu.Unlock()
	l := h.layouts[domain.WidgetHub]
	l.ID = domain.WidgetHub
	l.Visible = !l.Visible
	l.Pinned = true
	h.layouts[domain.WidgetHub] = l
	if l.Visible && h.snap.GameWindow.Found && !h.snap.GameWindow.Foreground {
		h.allowOnDesktop = true
	} else if !l.Visible && !h.layouts[domain.WidgetSettings].Visible {
		h.allowOnDesktop = false
	}
}

// Run starts the transparent Ebitengine window loop on the caller (main OS) thread.
func (h *OverlayHost) Run(ctx context.Context) error {
	h.ctx = ctx
	win32.EnablePerMonitorDPI()
	ebiten.SetWindowTitle(windowTitle)
	ebiten.SetWindowDecorated(false)
	ebiten.SetWindowFloating(false) // Win32 helper owns HWND_TOPMOST cleanly so Alt+Tab/taskbar work.
	ebiten.SetWindowMousePassthrough(true)
	ebiten.SetScreenClearedEveryFrame(true)

	if mon := ebiten.Monitor(); mon != nil {
		mw, mh := mon.Size()
		if mw > 0 && mh > 0 {
			h.screenW, h.screenH = win32.OverlayWindowBounds(mw, mh)
		}
	}
	ebiten.SetWindowSize(h.screenW, h.screenH)
	ebiten.SetWindowPosition(0, 0)

	// Apply WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE | WS_EX_LAYERED from a background goroutine
	// using SWP_ASYNCWINDOWPOS — calling synchronous SetWindowPos inside Update() deadlocks GLFW.
	go h.applyWin32StylesAsync(ctx)

	err := ebiten.RunGameWithOptions(h, &ebiten.RunGameOptions{
		ScreenTransparent: true,
		SkipTaskbar:       true,
		InitUnfocused:     true,
	})
	if err == ebiten.Termination {
		return nil
	}
	return err
}

func (h *OverlayHost) applyWin32StylesAsync(ctx context.Context) {
	ticker := time.NewTicker(80 * time.Millisecond)
	defer ticker.Stop()
	for range 120 {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if hwnd := win32.FindOverlayHWND(windowTitle); hwnd != 0 {
				h.hwnd.Store(hwnd)
				win32.ApplyNoActivateStyles(hwnd)
				return
			}
		}
	}
}

// Update handles Escape, dragging, flicker-free click-through, and strict Alt+Tab hiding.
func (h *OverlayHost) Update() error {
	if h.ctx != nil && h.ctx.Err() != nil {
		return ebiten.Termination
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		h.HideWidget(domain.WidgetHub)
		h.HideWidget(domain.WidgetSettings)
		h.mu.Lock()
		if l, ok := h.layouts[domain.WidgetPriceCheck]; ok && !l.Pinned {
			l.Visible = false
			h.layouts[domain.WidgetPriceCheck] = l
		}
		h.mu.Unlock()
	}

	hwnd := h.hwnd.Load()
	h.styleTicks++
	if hwnd != 0 && h.styleTicks%120 == 0 {
		win32.EnsureOverlayStyles(hwnd)
	}

	// Dynamic click-through toggle using our own Win32 SetClickThrough, which ONLY flips
	// WS_EX_TRANSPARENT and ALWAYS preserves WS_EX_LAYERED (fixing GLFW's full-black-screen bug).
	cx, cy := win32.CursorPos()
	scale := 1.0
	if mon := ebiten.Monitor(); mon != nil {
		if s := mon.DeviceScaleFactor(); s > 0 {
			scale = s
		}
	}
	fcx, fcy := float32(float64(cx)/scale), float32(float64(cy)/scale)
	overUI := h.draggingID != ""
	if !overUI {
		for _, r := range h.activeRects {
			if r.Contains(fcx, fcy) {
				overUI = true
				break
			}
		}
	}
	wantPassthrough := !overUI
	if wantPassthrough != h.passthrough && hwnd != 0 {
		h.passthrough = wantPassthrough
		win32.SetClickThrough(hwnd, wantPassthrough)
	}

	// Handle widget click & drag using physical VK_LBUTTON edge detection as well as Ebitengine's
	// input state so buttons always respond even under WS_EX_NOACTIVATE after flipping WS_EX_TRANSPARENT.
	lmbDown := win32.IsKeyDown(win32.VirtualKeyLButton) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	lmbJustPressed := lmbDown && !h.prevLMB
	h.prevLMB = lmbDown

	if h.draggingID != "" {
		if lmbDown {
			h.mu.Lock()
			if l, ok := h.layouts[h.draggingID]; ok {
				l.X = max(0, min(float32(h.screenW-120), fcx-h.dragOffsetX))
				l.Y = max(0, min(float32(h.screenH-40), fcy-h.dragOffsetY))
				h.layouts[h.draggingID] = l
			}
			h.mu.Unlock()
		} else {
			h.draggingID = ""
			h.persistLayouts()
		}
	} else if lmbJustPressed && overUI {
		clicked := false
		for i := len(h.hits) - 1; i >= 0; i-- {
			if h.hits[i].Rect.Contains(fcx, fcy) {
				if h.hits[i].OnClick != nil {
					h.hits[i].OnClick()
				}
				clicked = true
				break
			}
		}
		if !clicked {
			for i := len(h.drags) - 1; i >= 0; i-- {
				if h.drags[i].Rect.Contains(fcx, fcy) {
					d := h.drags[i]
					h.draggingID = d.ID
					h.dragOffsetX = fcx - d.Rect.X
					h.dragOffsetY = fcy - d.Rect.Y
					break
				}
			}
		}
	}

	// Strict Alt+Tab / taskbar safety: whenever PoE2 is running and NOT foreground,
	// demote topmost and hide immediately (unless user explicitly opened Hub via tray icon).
	shouldShow := h.computeShouldShow()
	if shouldShow {
		if h.hiddenOS && hwnd != 0 {
			win32.ShowWindowNoActivate(hwnd)
			h.hiddenOS = false
		}
		ebiten.SetTPS(60)
	} else {
		if !h.hiddenOS && hwnd != 0 {
			win32.HideWindow(hwnd)
			h.hiddenOS = true
		}
		ebiten.SetTPS(15)
	}
	return nil
}

func (h *OverlayHost) computeShouldShow() bool {
	if !h.anyVisible() {
		return false
	}
	h.mu.RLock()
	autoHide := h.snap.AutoHideOnBlur
	gameFound := h.snap.GameWindow.Found
	gameFG := h.snap.GameWindow.Foreground
	gameMin := h.snap.GameWindow.Minimized
	allowDesk := h.allowOnDesktop
	h.mu.RUnlock()

	if autoHide && gameFound && (!gameFG || gameMin) && !allowDesk {
		return false
	}
	return true
}

// Draw renders all visible widgets ordered by ZOrder plus expiring toast notifications.
func (h *OverlayHost) Draw(screen *ebiten.Image) {
	h.hits = h.hits[:0]
	h.drags = h.drags[:0]
	h.activeRects = h.activeRects[:0]

	h.mu.RLock()
	snap := h.snap
	layouts := make([]domain.WidgetLayout, 0, len(h.layouts))
	for _, l := range h.layouts {
		if l.Visible {
			layouts = append(layouts, l)
		}
	}
	h.mu.RUnlock()

	sort.Slice(layouts, func(i, j int) bool {
		return layouts[i].ZOrder < layouts[j].ZOrder
	})

	cx, cy := win32.CursorPos()
	scale := 1.0
	if mon := ebiten.Monitor(); mon != nil {
		if s := mon.DeviceScaleFactor(); s > 0 {
			scale = s
		}
	}
	fmx, fmy := float32(float64(cx)/scale), float32(float64(cy)/scale)

	for _, l := range layouts {
		if rect, ok := h.renderWidget(screen, l, snap, fmx, fmy); ok {
			h.activeRects = append(h.activeRects, rect)
		}
	}

	// Bottom-right compact toasts (above Windows taskbar area).
	toastW := h.theme.S(310)
	toastH := h.theme.S(42)
	ty := float32(h.screenH) - toastH - h.theme.S(54)
	now := time.Now()
	for i := len(snap.Toasts) - 1; i >= 0; i-- {
		toast := snap.Toasts[i]
		if now.Sub(toast.CreatedAt) > toast.TTL {
			continue
		}
		tr := rectF{X: float32(h.screenW) - toastW - 16, Y: ty, W: toastW, H: toastH}
		vector.FillRect(screen, tr.X, tr.Y, tr.W, tr.H, h.theme.BgCard, false)
		vector.FillRect(screen, tr.X, tr.Y, 3, tr.H, h.theme.ToneColor(toast.Level), false)
		vector.StrokeRect(screen, tr.X, tr.Y, tr.W, tr.H, 1, h.theme.BorderDim, false)
		drawText(screen, h.theme.FontSmall, truncate(toast.Title, 38), float64(tr.X+10), float64(tr.Y+h.theme.S(6)), h.theme.TextPrimary)
		drawText(screen, h.theme.FontSmall, truncate(toast.Body, 44), float64(tr.X+10), float64(tr.Y+h.theme.S(22)), h.theme.TextMuted)
		ty -= toastH + 6
	}
}

// Layout keeps crisp 1:1 physical pixel mapping.
func (h *OverlayHost) Layout(_, _ int) (int, int) {
	return h.screenW, h.screenH
}

func (h *OverlayHost) anyVisible() bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, l := range h.layouts {
		if l.Visible {
			return true
		}
	}
	return len(h.snap.Toasts) > 0
}

func (h *OverlayHost) isVisible(id domain.WidgetID) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.layouts[id].Visible
}

func (h *OverlayHost) togglePin(id domain.WidgetID) {
	h.mu.Lock()
	if l, ok := h.layouts[id]; ok {
		l.Pinned = !l.Pinned
		h.layouts[id] = l
	}
	h.mu.Unlock()
	h.persistLayouts()
}

func (h *OverlayHost) toggleMod(idx int, defaultVal bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	cur := defaultVal
	if v, ok := h.modOverrides[idx]; ok {
		cur = v
	}
	h.modOverrides[idx] = !cur
}

func (h *OverlayHost) isModSelected(idx int, defaultVal bool) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if v, ok := h.modOverrides[idx]; ok {
		return v
	}
	return defaultVal
}

func (h *OverlayHost) cycleStatus() {
	h.mu.Lock()
	order := []string{"securable", "available", "online", "any"}
	cur := 0
	for i, s := range order {
		if s == h.statusOpt {
			cur = i
			break
		}
	}
	next := order[(cur+1)%len(order)]
	h.statusOpt = next
	h.mu.Unlock()
	h.emitSettingsPatch(func(u *domain.OverlaySettingsUpdate) {
		u.StatusOption = next
	})
}

func (h *OverlayHost) effectiveStatus(snap domain.OverlaySnapshot) string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if h.statusOpt != "" {
		return h.statusOpt
	}
	if snap.StatusOption != "" {
		return snap.StatusOption
	}
	return "securable"
}

func (h *OverlayHost) emitSettingsPatch(fn func(*domain.OverlaySettingsUpdate)) {
	h.mu.Lock()
	cur := h.theme.Style
	upd := domain.OverlaySettingsUpdate{
		Theme:          cur.Theme,
		AccentColor:    cur.AccentColor,
		FontScale:      cur.FontScale,
		UIScale:        cur.UIScale,
		Opacity:        cur.Opacity,
		AutoHideOnBlur: h.snap.AutoHideOnBlur,
		CopyMode:       h.snap.CopyMode,
		StatusOption:   h.statusOpt,
		HotkeyPreset:   h.snap.Hotkeys.Preset,
		OnlyInGame:     h.snap.Hotkeys.OnlyInGame,
	}
	if upd.StatusOption == "" {
		upd.StatusOption = h.snap.StatusOption
	}
	if upd.HotkeyPreset == "" {
		upd.HotkeyPreset = "wasd"
	}
	fn(&upd)
	nextStyle := ClampStyle(StyleConfig{
		Theme:       upd.Theme,
		AccentColor: upd.AccentColor,
		FontScale:   upd.FontScale,
		UIScale:     upd.UIScale,
		Opacity:     upd.Opacity,
	})
	h.theme.ApplyStyle(nextStyle)
	h.snap.Theme = nextStyle.Theme
	h.snap.AccentColor = nextStyle.AccentColor
	h.snap.FontScale = nextStyle.FontScale
	h.snap.UIScale = nextStyle.UIScale
	h.snap.Opacity = nextStyle.Opacity
	h.snap.AutoHideOnBlur = upd.AutoHideOnBlur
	h.snap.CopyMode = upd.CopyMode
	h.snap.StatusOption = upd.StatusOption
	h.snap.Hotkeys.Preset = upd.HotkeyPreset
	h.snap.Hotkeys.OnlyInGame = upd.OnlyInGame
	cb := h.cb.OnSettingsChange
	h.mu.Unlock()

	if cb != nil {
		cb(upd)
	}
}

func (h *OverlayHost) persistLayouts() {
	if h.cb.OnLayoutChange == nil {
		return
	}
	h.mu.RLock()
	out := make([]domain.WidgetLayout, 0, len(h.layouts))
	for _, l := range h.layouts {
		out = append(out, l)
	}
	h.mu.RUnlock()
	h.cb.OnLayoutChange(out)
}
