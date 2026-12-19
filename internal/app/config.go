// Package app is the composition root wiring domain, PoE2 core, and adapters together
// with manual constructor dependency injection and structured lifecycle management.
package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/mapcheck"
)

// DefaultConfig returns clean, minimal, ToS-compliant defaults for first run.
func DefaultConfig() domain.AppConfig {
	var cfg domain.AppConfig
	cfg.General.League = "auto"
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

	// Modern Codex / ChatGPT dark-gray palette with crisp, minimal defaults.
	cfg.Overlay.Theme = "codex"
	cfg.Overlay.AccentColor = "#10a37f"
	cfg.Overlay.FontScale = 1.0
	cfg.Overlay.UIScale = 1.0
	cfg.Overlay.Opacity = 0.94
	cfg.Overlay.AutoHideOnBlur = true
	cfg.Overlay.AutoHidePriceCard = true
	cfg.Overlay.PriceCardMarginPx = 16
	cfg.Overlay.ShowEconomyBar = true
	cfg.Overlay.ShowZoneTimer = false
	cfg.Overlay.ShowTradeWhispers = false

	// Hotkeys only activate while PoE2 is focused.
	// Default preset is "wasd" so W/A/S/D movement is never interrupted.
	cfg.Hotkeys.OnlyInGame = true
	ApplyHotkeyPreset(&cfg, "wasd")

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

// ApplyHotkeyPreset applies either the "wasd" (no W/A/S/D collisions) or "classic" chord set.
func ApplyHotkeyPreset(cfg *domain.AppConfig, preset string) {
	switch strings.ToLower(strings.TrimSpace(preset)) {
	case "classic":
		cfg.Hotkeys.Preset = "classic"
		cfg.Hotkeys.PriceCheck = "Ctrl+D"
		cfg.Hotkeys.PriceCheckPinned = "Ctrl+Alt+D"
		cfg.Hotkeys.Wiki = "Alt+W"
		cfg.Hotkeys.WidgetHub = "Shift+Space"
		cfg.Hotkeys.Hideout = "F5"
		cfg.Hotkeys.CharSelect = "F9"
		cfg.Hotkeys.PanicHide = "Ctrl+Alt+H"
	default:
		cfg.Hotkeys.Preset = "wasd"
		cfg.Hotkeys.PriceCheck = "Ctrl+E"
		cfg.Hotkeys.PriceCheckPinned = "Ctrl+Alt+E"
		cfg.Hotkeys.Wiki = "Alt+Q"
		cfg.Hotkeys.WidgetHub = "Shift+Space"
		cfg.Hotkeys.Hideout = "F5"
		cfg.Hotkeys.CharSelect = "F9"
		cfg.Hotkeys.PanicHide = "Ctrl+Alt+H"
	}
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
	normalizeConfig(&cfg)
	return cfg, nil
}

// SaveConfig atomically writes cfg as TOML to path (creating parent directories if needed).
func SaveConfig(path string, cfg domain.AppConfig) error {
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("empty config path")
	}
	normalizeConfig(&cfg)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	data, err := toml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("write temp config: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("commit config: %w", err)
	}
	return nil
}

func normalizeConfig(cfg *domain.AppConfig) {
	if strings.TrimSpace(cfg.General.League) == "" {
		cfg.General.League = "auto"
	}
	if strings.TrimSpace(cfg.General.Realm) == "" {
		cfg.General.Realm = "poe2"
	}
	if strings.TrimSpace(cfg.Trade.StatusOption) == "" {
		cfg.Trade.StatusOption = "securable"
	}
	if cfg.Trade.MaxFetchItems <= 0 {
		cfg.Trade.MaxFetchItems = 20
	}
	switch strings.ToLower(strings.TrimSpace(cfg.Overlay.Theme)) {
	case "codex", "slate", "obsidian":
		cfg.Overlay.Theme = strings.ToLower(strings.TrimSpace(cfg.Overlay.Theme))
	default:
		cfg.Overlay.Theme = "codex"
	}
	if strings.TrimSpace(cfg.Overlay.AccentColor) == "" {
		cfg.Overlay.AccentColor = "#10a37f"
	}
	if cfg.Overlay.FontScale < 0.85 || cfg.Overlay.FontScale > 1.40 {
		cfg.Overlay.FontScale = 1.0
	}
	if cfg.Overlay.UIScale < 0.85 || cfg.Overlay.UIScale > 1.35 {
		cfg.Overlay.UIScale = 1.0
	}
	if cfg.Overlay.Opacity < 0.55 || cfg.Overlay.Opacity > 1.0 {
		cfg.Overlay.Opacity = 0.94
	}
	if cfg.Hotkeys.PriceCheck == "" {
		ApplyHotkeyPreset(cfg, cfg.Hotkeys.Preset)
	}
	if cfg.Hotkeys.Preset == "" {
		cfg.Hotkeys.Preset = "wasd"
	}
}

// DataDir returns the per-user application data directory for config, SQLite, logs, and DPAPI secrets.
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

// DefaultConfigPath returns %APPDATA%\poe2-luxury-helper\config.toml.
func DefaultConfigPath() (string, error) {
	dir, err := DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.toml"), nil
}
