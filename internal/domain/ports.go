package domain

import (
	"context"
	"errors"
)

// ErrNotModified indicates an economy source returned HTTP 304 Not Modified for all categories.
var ErrNotModified = errors.New("resource not modified")

// EconomySource fetches normalized league market data from a community API.
type EconomySource interface {
	Name() string
	FetchSnapshot(ctx context.Context, league string) (*EconomySnapshot, error)
}

// TradeClient talks to the official pathofexile.com/api/trade2 endpoints.
type TradeClient interface {
	FetchStats(ctx context.Context) (*StatIndex, error)
	FetchLeagues(ctx context.Context) ([]string, error)
	Search(ctx context.Context, league string, payload []byte) (queryID string, itemIDs []string, total int, err error)
	FetchListings(ctx context.Context, queryID string, itemIDs []string, rates CurrencyRates) ([]TradeListing, error)
	SearchURL(league, queryID string) string
	RateLimitStatuses() []RateLimitStatus
}

// SecretStore securely stores sensitive user credentials (e.g. POESESSID, OAuth tokens)
// using OS-protected encryption (Windows DPAPI / Credential Manager).
type SecretStore interface {
	Get(key string) (string, error)
	Set(key, value string) error
	Delete(key string) error
}

// Store persists snapshots, static API caches, widget layouts, trade history, and live searches.
type Store interface {
	SaveEconomySnapshot(ctx context.Context, snap *EconomySnapshot) error
	LoadEconomySnapshot(ctx context.Context, league string) (*EconomySnapshot, error)
	SaveHTTPCache(ctx context.Context, key, etag string, body []byte) error
	LoadHTTPCache(ctx context.Context, key string) (etag string, body []byte, ok bool, err error)
	SaveWidgetLayouts(ctx context.Context, layouts []WidgetLayout) error
	LoadWidgetLayouts(ctx context.Context) ([]WidgetLayout, error)
	SaveLiveSearches(ctx context.Context, searches []LiveSearchConfig) error
	LoadLiveSearches(ctx context.Context) ([]LiveSearchConfig, error)
	AppendTradeHistory(ctx context.Context, ev LogEvent) error
	LoadTradeHistory(ctx context.Context, limit int) ([]LogEvent, error)
	Close() error
}

// Clipboard abstracts OS clipboard read/write.
type Clipboard interface {
	ReadText() (string, error)
	WriteText(text string) error
}

// OverlayCallbacks are actions triggered by the user clicking inside the overlay UI.
type OverlayCallbacks struct {
	OnRunLiveSearch      func(item Item, opts TradeQueryOptions)
	OnCopyText           func(text string)
	OnOpenURL            func(url string)
	OnExecuteChatCommand func(cmd ChatCommand)
	OnSavePOESESSID      func(token string) error
	OnLeagueChange       func(league string)
	OnLayoutChange       func(layouts []WidgetLayout)
	OnPanicHide          func()
	OnRefreshEconomy     func()
	OnQuit               func()
}

// OverlaySnapshot is the immutable view state pushed from app layer to renderer.
type OverlaySnapshot struct {
	League          string
	Language        string
	StatusOption    string
	Opacity         float64
	CopyMode        string
	ChatCopyOnly    bool
	AutoHideOnBlur  bool
	HasPOESESSID    bool
	GameWindow      GameWindowState
	Economy         *EconomySnapshot
	PriceResult     *PriceCheckResult
	MapReport       *MapReport
	Whispers        []LogEvent
	LiveMatches     []LiveSearchMatch
	CurrentZone     string
	ZoneEnteredAt   int64
	ZoneHistory     []string
	ChatCommands    []ChatCommand
	CheatSheets     []CheatSheet
	RateLimits      []RateLimitStatus
	Toasts          []ToastMessage
	Layouts         []WidgetLayout
	CursorX         int
	CursorY         int
	Pinned          bool
	LastWhisperFrom string
}

// OverlayHost abstracts the concrete UI rendering engine (Ebitengine / Gio / headless test stub).
type OverlayHost interface {
	ApplySnapshot(snap OverlaySnapshot)
	ShowWidget(id WidgetID, pinned bool)
	HideWidget(id WidgetID)
	HideAll()
	ToggleHub()
	Run(ctx context.Context) error
}
