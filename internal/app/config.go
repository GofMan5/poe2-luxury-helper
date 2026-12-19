// Package app is the composition root wiring domain, PoE2 core, and adapters together
// with manual constructor dependency injection and structured lifecycle management.
package app

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/mapcheck"
)

// DefaultConfig returns safe, ToS-compliant defaults for first run.
func DefaultConfig() domain.AppConfig {
	var cfg domain.AppConfig
	cfg.General.League = "Standard"
	cfg.General.Realm = "poe2"
	cfg.General.Language = "ru"
	cfg.General.LogLevel = "info"

	cfg.ToS.CopyMode = "hotkey"
	cfg.ToS.ChatCopyOnly = true

	cfg.Trade.StatusOption = "securable"
	cfg.Trade.ModRangePercent = 10
	cfg.Trade.MaxFetchItems = 20
	cfg.Trade.CacheTTLMinutes = 60
	cfg.Trade.ScoutIntervalMinutes = 15
	cfg.Trade.LiveSearchDebounceMS = 350

	cfg.Overlay.Opacity = 0.94
	cfg.Overlay.AutoHideOnBlur = true
	cfg.Overlay.AutoHidePriceCard = true
	cfg.Overlay.PriceCardMarginPx = 16
	cfg.Overlay.ShowEconomyBar = true
	cfg.Overlay.ShowZoneTimer = true
	cfg.Overlay.ShowTradeWhispers = true

	cfg.Hotkeys.PriceCheck = "Ctrl+D"
	cfg.Hotkeys.PriceCheckPinned = "Ctrl+Alt+D"
	cfg.Hotkeys.Wiki = "Alt+W"
	cfg.Hotkeys.WidgetHub = "Shift+Space"
	cfg.Hotkeys.Hideout = "F5"
	cfg.Hotkeys.CharSelect = "F9"
	cfg.Hotkeys.PanicHide = "Ctrl+Alt+H"

	cfg.MapCheck.DangerMods = append([]string(nil), mapcheck.DefaultDangerMods...)
	cfg.MapCheck.WarnMods = append([]string(nil), mapcheck.DefaultWarnMods...)

	cfg.ChatCommands = []domain.ChatCommand{
		{Label: "Hideout", Command: "/hideout", Hotkey: "F5"},
		{Label: "Char Select", Command: "/exit", Hotkey: "F9"},
		{Label: "Remaining", Command: "/remaining"},
		{Label: "Invite Last", Command: "/invite @last"},
	}
	return cfg
}

// LoadConfig reads TOML configuration from path if present, falling back to DefaultConfig.
func LoadConfig(path string) (domain.AppConfig, error) {
	cfg := DefaultConfig()
	if path == "" {
		return cfg, nil
	}
	data, err := os.ReadFile(path) //nolint:gosec // user-configured TOML config path
	if os.IsNotExist(err) {
		return cfg, nil
	}
	if err != nil {
		return cfg, fmt.Errorf("read config %s: %w", path, err)
	}
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parse config %s: %w", path, err)
	}
	if cfg.General.League == "" {
		cfg.General.League = "Standard"
	}
	if cfg.Trade.StatusOption == "" {
		cfg.Trade.StatusOption = "securable"
	}
	if cfg.Trade.MaxFetchItems <= 0 {
		cfg.Trade.MaxFetchItems = 20
	}
	if cfg.Overlay.Opacity <= 0.3 || cfg.Overlay.Opacity > 1.0 {
		cfg.Overlay.Opacity = 0.94
	}
	return cfg, nil
}

// DataDir returns the per-user application data directory for SQLite and DPAPI secrets.
func DataDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config dir: %w", err)
	}
	dir := filepath.Join(base, "poe2-luxury-helper")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", fmt.Errorf("create app data dir: %w", err)
	}
	return dir, nil
}
