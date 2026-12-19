# Project Layout Blueprint

Проект следует стандартной идиоматичной структуре Go (`cmd/`, `internal/`, `testdata/`, `configs/`). Каталог `pkg/` **не создаётся** заранее — он появится только если выделится стабильная переиспользуемая библиотека (например, чистый `poe2parse`).

## Целевое дерево файлов

```text
poe2-luxury-helper/
├── AGENTS.md                       # Lean operational contract for agents
├── README.md                       # Human entry point
├── go.mod                          # Go 1.25+, module path lowercase
├── go.sum
├── Makefile                        # Or Taskfile.yml: build, test, lint, bench
├── .golangci.yml                   # Strict linter config
├── .gitignore
├── configs/
│   └── config.example.toml         # Safe defaults (no secrets!)
├── docs/                           # Modular living documentation
├── cmd/
│   ├── poe2overlay/                # Main desktop overlay app (thin main.go)
│   │   └── main.go
│   └── poe2probe/                  # Optional CLI dev tool: test parser, APIs, rate headers
│       └── main.go
├── internal/
│   ├── app/                        # Composition root, manual DI, config, lifecycle (errgroup)
│   │   ├── app.go
│   │   ├── config.go
│   │   └── eventbus.go
│   ├── domain/                     # Pure Go models & interfaces (NO OS/UI/HTTP imports!)
│   │   ├── item.go                 # Parsed PoE2 item, modifiers, sockets, runes, rarity
│   │   ├── mod.go                  # Stat ID, roll range, tier, prefix/suffix, source
│   │   ├── price.go                # Valuation, listing, currency conversion, confidence
│   │   ├── event.go                # ZoneEntered, TradeWhisper, HotkeyPressed, WindowChanged
│   │   └── ports.go                # Interfaces: Renderer, EconomySource, TradeClient, Store, SecretStore
│   ├── poe2/
│   │   ├── parser/                 # Clipboard text parser (Ctrl+C & Ctrl+Alt+C)
│   │   │   ├── parser.go
│   │   │   └── testdata/           # Golden PoE2 item dumps from real patches
│   │   ├── statmatch/              # Stat index + fast matching against trade2/data/stats
│   │   ├── query/                  # Builder for POST /api/trade2/search JSON payloads
│   │   ├── logparser/              # Client.txt line parser (zone, whisper, trade)
│   │   │   └── testdata/           # Real Client.txt snippets
│   │   └── valuation/              # Pure math: percentiles, outlier trimming, divine/exalt/chaos normalization
│   ├── adapters/
│   │   ├── trade2/                 # Official api/trade2 HTTP + coder/websocket Live Search
│   │   │   ├── client.go
│   │   │   ├── ratelimit.go        # Dynamic X-Rate-Limit-* parser & priority scheduler
│   │   │   ├── live.go             # WebSocket stream + reconnect + batching(<=10)
│   │   │   └── oauth.go            # Optional OAuth 2.1 PKCE / token refresh
│   │   ├── economy/
│   │   │   ├── poeninja/           # poe.ninja PoE2 API client (ETag + hourly cadence)
│   │   │   ├── poe2scout/          # api.poe2scout.com OpenAPI v1 client
│   │   │   └── resolver.go         # Primary/fallback + atomic.Pointer snapshot swap
│   │   ├── store/
│   │   │   └── sqlite/             # modernc.org/sqlite (CGO-free): snapshots, static data, history, migrations
│   │   ├── secrets/                # Windows DPAPI / Credential Manager wrapper (POESESSID, OAuth tokens)
│   │   ├── platform/
│   │   │   └── win32/              # Build-tagged (windows): HWND styles, foreground detect, DPI, monitor rect
│   │   ├── input/
│   │   │   ├── hotkey/             # golang.design/x/hotkey + per-game gating
│   │   │   ├── clipboard/          # golang.design/x/clipboard (read/write safe)
│   │   │   └── logtail/            # Seek-to-EOF Windows-safe Client.txt tailer
│   │   ├── overlay/
│   │   │   ├── ebiten/             # Primary PoC/renderer adapter implementing domain/OverlayHost
│   │   │   ├── gio/                # Alternative PoC renderer adapter (pure event-driven)
│   │   │   ├── theme/              # Palette, glass card tokens, typography, icons
│   │   │   └── widgets/            # PriceCheckCard, TradeFeed, EconomyBar, ZoneTimer, CheatSheet
│   │   └── tray/                   # gogpu/systray (CGO-free)
│   └── obs/                        # slog setup, secret redaction handler, optional local pprof flag
└── assets/                         # Embedded via //go:embed (fonts: Inter/JetBrains Mono, icons)
```

## Правила зависимостей (Import Rules)

```text
cmd/*       ──► internal/app, internal/obs
internal/app ──► internal/domain, internal/poe2/*, internal/adapters/*
internal/adapters/* ──► internal/domain (и внешние либы)
internal/poe2/*     ──► internal/domain (ТОЛЬКО stdlib + domain, минимум либ)
internal/domain     ──► ТОЛЬКО stdlib
```

### Жёсткие запреты
- `internal/domain` **не импортирует** ни одного внешнего модуля.
- `internal/poe2/*` **не импортирует** `windows`, `ebiten`, `gio`, `sqlite`, `net/http`.
- `internal/adapters/overlay/*` **не ходит** напрямую в сеть, SQLite или `Client.txt`.
- Никаких `utils/`, `helpers/`, `common/` пакетов — называй пакет по роли (`parser`, `ratelimit`, `valuation`).
- Никаких циклических импортов и `init()` с побочными эффектами.

## Сборка

```powershell
# Основная сборка (pure Go, без CGO, скрытое консольное окно на Windows)
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags="-s -w -H=windowsgui" -o bin/poe2overlay.exe ./cmd/poe2overlay

# Dev-сборка с консолью и pprof флагом
go build -o bin/poe2overlay-dev.exe ./cmd/poe2overlay
```

> Примечание: если в результате PoC будет выбран `Ebitengine`, на Windows `Ebitengine` работает **без CGO** (`CGO_ENABLED=0` через purego!). Проверяем это в Phase 0 spike.
