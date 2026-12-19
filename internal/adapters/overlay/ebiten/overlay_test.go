package ebiten

import (
	"testing"
	"time"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

func TestThemeAndStyleConfig(t *testing.T) {
	if _, ok := ParseHexColor("#10a37f"); !ok {
		t.Fatal("expected valid hex color")
	}
	if _, ok := ParseHexColor("bad"); ok {
		t.Fatal("expected invalid hex color")
	}

	clamped := ClampStyle(StyleConfig{Theme: "unknown", AccentColor: "nope", FontScale: 9, UIScale: 0.1, Opacity: 0.1})
	if clamped.Theme != "codex" || clamped.FontScale != 1.0 || clamped.UIScale != 1.0 || clamped.Opacity != 0.94 {
		t.Fatalf("unexpected clamped style: %+v", clamped)
	}

	th := NewTheme(0.92)
	for _, name := range ThemeNames {
		th.ApplyStyle(StyleConfig{Theme: name, FontScale: 1.15, UIScale: 1.1, Opacity: 0.9})
		if th.Style.Theme != name || th.FontTitle == nil || th.FontMono == nil {
			t.Fatalf("theme %q failed to apply", name)
		}
	}
	if got := th.S(100); got < 109 || got > 111 {
		t.Fatalf("unexpected scaled value: %v", got)
	}
	for _, r := range []domain.Rarity{domain.RarityMagic, domain.RarityRare, domain.RarityUnique, domain.RarityCurrency, domain.RarityGem, domain.RarityNormal} {
		if th.RarityColor(r).A != 255 {
			t.Fatalf("expected opaque rarity color for %v", r)
		}
	}
	for _, tone := range []string{"gold", "fire", "cold", "lightning", "chaos", "danger", "warn", "good", "muted"} {
		if th.ToneColor(tone).A != 255 {
			t.Fatalf("expected opaque tone color for %q", tone)
		}
	}
}

func TestOverlayMinimalDefaultsAndFocusRules(t *testing.T) {
	var savedLayouts []domain.WidgetLayout
	var savedSettings domain.OverlaySettingsUpdate
	h := NewOverlayHost(StyleConfig{Theme: "codex", Opacity: 0.94}, domain.OverlayCallbacks{
		OnLayoutChange:   func(l []domain.WidgetLayout) { savedLayouts = l },
		OnSettingsChange: func(u domain.OverlaySettingsUpdate) { savedSettings = u },
	})

	// Minimal default: ONLY EconomyBar is visible on first run.
	if !h.isVisible(domain.WidgetEconomyBar) {
		t.Fatal("EconomyBar should be visible by default")
	}
	for _, id := range []domain.WidgetID{
		domain.WidgetTradeWhisper, domain.WidgetLiveFeed, domain.WidgetStopwatch,
		domain.WidgetStashRegex, domain.WidgetChatCommands, domain.WidgetCheatSheet,
		domain.WidgetSettings, domain.WidgetHub,
	} {
		if h.isVisible(id) {
			t.Fatalf("widget %q should be hidden by default to avoid clutter", id)
		}
	}

	// Alt+Tab / background PoE2 must hide overlay so taskbar is never obstructed.
	h.ApplySnapshot(domain.OverlaySnapshot{
		AutoHideOnBlur: true,
		GameWindow:     domain.GameWindowState{Found: true, Foreground: false},
	})
	if h.computeShouldShow() {
		t.Fatal("overlay must hide when PoE2 is running in background")
	}

	// Explicit tray ToggleHub allows showing on desktop temporarily.
	h.ToggleHub()
	if !h.computeShouldShow() {
		t.Fatal("expected tray-opened Hub to be visible on desktop")
	}
	h.HideWidget(domain.WidgetHub)
	if h.computeShouldShow() {
		t.Fatal("expected overlay to re-hide once Hub closes on desktop")
	}

	// Foreground PoE2 shows overlay.
	h.ApplySnapshot(domain.OverlaySnapshot{
		AutoHideOnBlur: true,
		GameWindow:     domain.GameWindowState{Found: true, Foreground: true},
		StatusOption:   "securable",
	})
	if !h.computeShouldShow() {
		t.Fatal("expected overlay visible while PoE2 is foreground")
	}

	// Widget state helpers.
	h.ShowWidget(domain.WidgetPriceCheck, false)
	h.togglePin(domain.WidgetPriceCheck)
	if len(savedLayouts) == 0 {
		t.Fatal("expected OnLayoutChange to fire on togglePin")
	}
	h.toggleMod(0, true)
	if h.isModSelected(0, true) {
		t.Fatal("expected mod 0 toggled off")
	}
	h.cycleStatus()
	if savedSettings.StatusOption != "available" {
		t.Fatalf("expected status cycled to available, got %q", savedSettings.StatusOption)
	}
	h.emitSettingsPatch(func(u *domain.OverlaySettingsUpdate) {
		u.Theme = "slate"
		u.FontScale = 1.2
		u.HotkeyPreset = "wasd"
	})
	if h.theme.Style.Theme != "slate" || savedSettings.FontScale != 1.2 {
		t.Fatalf("settings patch did not apply cleanly: %+v", savedSettings)
	}
	h.HideAll()
	if h.anyVisible() {
		t.Fatal("HideAll must hide all widgets")
	}
}

func TestOverlayHelpers(t *testing.T) {
	r := rectF{X: 10, Y: 20, W: 100, H: 50}
	if !r.Contains(50, 40) || r.Contains(5, 40) {
		t.Fatal("rectF.Contains mismatch")
	}
	if got := truncate("abcdef", 4); got != "abc…" {
		t.Fatalf("truncate got %q", got)
	}
	if got := truncate("ab", 1); got != "…" {
		t.Fatalf("truncate(1) got %q", got)
	}
	if got := formatDuration(3661 * time.Second); got != "01:01:01" {
		t.Fatalf("formatDuration got %q", got)
	}
	if got := formatDuration(65 * time.Second); got != "01:05" {
		t.Fatalf("formatDuration got %q", got)
	}
	if got := shortAge(time.Time{}); got != "" {
		t.Fatalf("shortAge zero got %q", got)
	}
	if got := shortAge(time.Now().Add(-90 * time.Second)); got != "1m" {
		t.Fatalf("shortAge 90s got %q", got)
	}
}
