package domain

import "time"

// EventKind identifies strongly typed events published over the app event bus.
type EventKind string

// EventKind values emitted over the application event bus.
const (
	EventHotkey          EventKind = "hotkey"
	EventZoneEntered     EventKind = "zone_entered"
	EventTradeWhisper    EventKind = "trade_whisper"
	EventChatWhisper     EventKind = "chat_whisper"
	EventWindowState     EventKind = "window_state"
	EventPriceResult     EventKind = "price_result"
	EventEconomyUpdated  EventKind = "economy_updated"
	EventLiveSearchMatch EventKind = "live_search_match"
	EventRateLimitUpdate EventKind = "rate_limit_update"
	EventToast           EventKind = "toast"
)

// HotkeyAction enumerates user-bound global actions.
type HotkeyAction string

// HotkeyAction values for global shortcuts.
const (
	ActionPriceCheck       HotkeyAction = "price_check"
	ActionPriceCheckPinned HotkeyAction = "price_check_pinned"
	ActionOpenWiki         HotkeyAction = "open_wiki"
	ActionToggleWidgetHub  HotkeyAction = "toggle_widget_hub"
	ActionHideout          HotkeyAction = "hideout"
	ActionCharSelect       HotkeyAction = "char_select"
	ActionPanicHide        HotkeyAction = "panic_hide"
)

// TradeDirection distinguishes incoming vs outgoing whispers.
type TradeDirection string

// TradeDirection values for Client.txt whispers.
const (
	DirIncoming TradeDirection = "incoming"
	DirOutgoing TradeDirection = "outgoing"
)

// LogEvent represents a parsed line from PoE2 Client.txt.
type LogEvent struct {
	Timestamp  time.Time
	Kind       EventKind
	ZoneName   string
	PlayerName string
	Direction  TradeDirection
	ItemName   string
	PriceText  string
	League     string
	TabInfo    string
	Message    string
	RawLine    string
}

// Rect represents a screen rectangle in physical pixels.
type Rect struct {
	X int
	Y int
	W int
	H int
}

// GameWindowState captures the live state of the PoE2 OS window.
type GameWindowState struct {
	Found               bool
	Foreground          bool
	Minimized           bool
	ExclusiveFullscreen bool
	ClientRect          Rect
	DPIScale            float64
	Title               string
	ExecutablePath      string
}

// LiveSearchConfig describes a user-managed WebSocket live search.
type LiveSearchConfig struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	League  string `json:"league"`
	QueryID string `json:"query_id"`
	Enabled bool   `json:"enabled"`
}

// LiveSearchMatch is a toast item emitted when a Live Search WS receives a new listing.
type LiveSearchMatch struct {
	SearchName string
	League     string
	QueryID    string
	Listing    TradeListing
	ReceivedAt time.Time
}

// ToastMessage is a short non-blocking notification rendered inside the overlay.
type ToastMessage struct {
	Level     string // "info", "warn", "error", "success"
	Title     string
	Body      string
	CreatedAt time.Time
	TTL       time.Duration
}

// WidgetID identifies each movable/toggleable overlay widget (EE2 wm parity).
type WidgetID string

// WidgetID values for all overlay widgets.
const (
	WidgetPriceCheck   WidgetID = "price_check"
	WidgetMapCheck     WidgetID = "map_check"
	WidgetEconomyBar   WidgetID = "economy_bar"
	WidgetTradeWhisper WidgetID = "trade_whispers"
	WidgetLiveFeed     WidgetID = "live_feed"
	WidgetStopwatch    WidgetID = "stopwatch"
	WidgetStashRegex   WidgetID = "stash_regex"
	WidgetChatCommands WidgetID = "chat_commands"
	WidgetCheatSheet   WidgetID = "cheat_sheet"
	WidgetHub          WidgetID = "widget_hub"
	WidgetSettings     WidgetID = "settings"
)

// WidgetLayout stores position and state persisted in SQLite.
type WidgetLayout struct {
	ID      WidgetID `json:"id"`
	X       float32  `json:"x"`
	Y       float32  `json:"y"`
	Visible bool     `json:"visible"`
	Pinned  bool     `json:"pinned"`
	ZOrder  int      `json:"z_order"`
}

// ChatCommand defines a single 1-action-per-keypress/click chat command.
type ChatCommand struct {
	Label   string `toml:"label" json:"label"`
	Command string `toml:"command" json:"command"`
	Hotkey  string `toml:"hotkey,omitempty" json:"hotkey,omitempty"`
}

// CheatSheet describes a quick-reference overlay sheet.
type CheatSheet struct {
	ID    string
	Title string
	Rows  []CheatSheetRow
}

// CheatSheetRow holds one key/value entry inside a cheat sheet.
type CheatSheetRow struct {
	Key   string
	Value string
	Note  string
	Tone  string // "gold", "cold", "fire", "lightning", "chaos", "danger", "muted"
}

// TradeQueryOptions tunes generated /api/trade2/search queries.
type TradeQueryOptions struct {
	League          string
	StatusOption    string // "securable", "available", "online", "any"
	ModRangePercent int    // e.g., 10 -> +/- 10%
	UseCorrupted    *bool
	UseItemLevel    bool
	UseQuality      bool
	UseWaystoneTier bool
	MaxListings     int
}

// AppConfig holds typed application configuration loaded from TOML.
type AppConfig struct {
	General struct {
		League        string `toml:"league"`
		Realm         string `toml:"realm"`
		Language      string `toml:"language"`
		ClientLogPath string `toml:"client_log_path"`
		ContactEmail  string `toml:"contact_email"`
		LogLevel      string `toml:"log_level"`
	} `toml:"general"`
	ToS struct {
		CopyMode     string `toml:"copy_mode"`      // "manual" or "hotkey"
		ChatCopyOnly bool   `toml:"chat_copy_only"` // true = safest default
	} `toml:"tos"`
	Trade struct {
		StatusOption         string `toml:"status_option"`
		ModRangePercent      int    `toml:"mod_range_percent"`
		MaxFetchItems        int    `toml:"max_fetch_items"`
		CacheTTLMinutes      int    `toml:"cache_ttl_minutes"`
		ScoutIntervalMinutes int    `toml:"scout_interval_minutes"`
		LiveSearchDebounceMS int    `toml:"live_search_debounce_ms"`
	} `toml:"trade"`
	Overlay struct {
		Theme             string  `toml:"theme"`        // "codex", "slate", "obsidian"
		AccentColor       string  `toml:"accent_color"` // hex e.g. "#10a37f"
		FontScale         float64 `toml:"font_scale"`   // 0.85 .. 1.40
		UIScale           float64 `toml:"ui_scale"`     // 0.85 .. 1.35
		Opacity           float64 `toml:"opacity"`
		AutoHideOnBlur    bool    `toml:"auto_hide_on_blur"`
		AutoHidePriceCard bool    `toml:"auto_hide_price_card"`
		PriceCardMarginPx int     `toml:"price_card_margin_px"`
		ShowEconomyBar    bool    `toml:"show_economy_bar"`
		ShowZoneTimer     bool    `toml:"show_zone_timer"`
		ShowTradeWhispers bool    `toml:"show_trade_whispers"`
		PprofAddr         string  `toml:"pprof_addr"`
	} `toml:"overlay"`
	Hotkeys struct {
		OnlyInGame       bool   `toml:"only_in_game"` // true = register hotkeys strictly while PoE2 is focused
		Preset           string `toml:"preset"`       // "wasd" or "classic"
		PriceCheck       string `toml:"price_check"`
		PriceCheckPinned string `toml:"price_check_pinned"`
		Wiki             string `toml:"wiki"`
		WidgetHub        string `toml:"widget_hub"`
		Hideout          string `toml:"hideout"`
		CharSelect       string `toml:"char_select"`
		PanicHide        string `toml:"panic_hide"`
	} `toml:"hotkeys"`
	MapCheck struct {
		DangerMods []string `toml:"danger_mods"`
		WarnMods   []string `toml:"warn_mods"`
	} `toml:"map_check"`
	ChatCommands []ChatCommand `toml:"chat_commands"`
}
