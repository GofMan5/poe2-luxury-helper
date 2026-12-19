<div align="center">

# POE2 Luxury Helper

**Ultra-fast, low-RAM, ToS-safe Path of Exile 2 desktop overlay & trade helper written in pure Go.**

[![CI](https://github.com/GofMan5/poe2-luxury-helper/actions/workflows/ci.yml/badge.svg)](https://github.com/GofMan5/poe2-luxury-helper/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/GofMan5/poe2-luxury-helper?color=c8a25f&label=release)](https://github.com/GofMan5/poe2-luxury-helper/releases/latest)
[![Go Version](https://img.shields.io/badge/Go-1.27%2B%20%7C%20CGO__ENABLED%3D0-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Platform](https://img.shields.io/badge/Platform-Windows%2010%2F11%20x64-0078D6?logo=windows&logoColor=white)](https://github.com/GofMan5/poe2-luxury-helper/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-c8a25f.svg)](LICENSE)

*Pure-Go alternative to Electron-based PoE2 overlays — ~29 MB single binary (**10.3 MB** Inno Setup installer), zero Chromium, zero CGO, built-in SHA-256 verified auto-updates.*

[Download](#-installation) • [Features](#-features) • [Hotkeys](#-default-hotkeys) • [Architecture](#-architecture) • [ToS Safety](#-tos-safety--disclaimer) • [Docs](docs/README.md)

</div>

---

## Why POE2 Luxury Helper?

Most Path of Exile overlays embed Chromium/Electron and sit at **200–450+ MB RAM** permanently. **POE2 Luxury Helper** is built from scratch in **pure Go (`CGO_ENABLED=0`)** on top of a transparent click-through **Ebitengine v2** window styled in an obsidian-and-gold PoE2 aesthetic:

| Metric | POE2 Luxury Helper | Typical Electron Overlay |
| --- | --- | --- |
| Release binary | **~29 MB** (smaller installer via LZMA2) | 150–300 MB |
| Runtime | **Pure Go (`CGO_ENABLED=0`)** | Chromium + Node.js |
| Target idle RAM | **≤ 60 MB** | 200–450+ MB |
| Focus stealing | **`WS_EX_NOACTIVATE` + dynamic click-through** | Often steals focus or glitches transparency |
| Hidden state | **`SW_HIDE` + `auto_hide_on_blur`** | Often keeps compositing |
| Auto-updates | **`go-selfupdate` + SHA-256 `checksums.txt`** | Custom / heavy updater |

---

## Features

Full [Exiled Exchange 2 parity matrix →](docs/overlay/ee2-parity.md)

- **Instant Price Check (`Ctrl+D` / `Ctrl+Alt+D` pinned)** — fast-path valuation from cached `poe.ninja` + `poe2scout` snapshots, live `api/trade2` search with async **`securable`** status support, IQR outlier trimming, price-fix detection, and sparklines.
- **Full PoE2 Item Parsing (`Ctrl+C` & `Ctrl+Alt+C`)** — Normal/Magic/Rare/Unique/Currency/Gem, weapon DPS (with Q20 projection), AR/EV/ES/Spirit, Waystones, Runes/Sockets, prefix/suffix tags, tier badges (`T1..Tn`), roll percentile bars, and pseudo-stats (Total Elemental Resistance, Total Attributes, Life, Mana).
- **Adaptive GGG Rate Limiter** — parses dynamic `X-Rate-Limit-*` headers per scope (`ip`, `account`) with a safety margin so your browser trade tabs stay unblocked. Strict ≤ 10 ID chunks per `/fetch/`.
- **Live Search Feed (WebSocket)** — native `coder/websocket` client for `wss://.../api/trade2/live/poe2/...` with jitter reconnect and debounced batching.
- **Waystone / Map Check & Stash Regex Builder** — configurable danger/warn rules and compact one-click anti-hazard stash regex generation.
- **`Client.txt` Watcher & Trade Whisper Panel** — Windows-safe read-only tailing (`FILE_SHARE_READ|WRITE|DELETE`, seek-to-EOF, rotation recovery) for zones and trade whispers (including PoE2 EA format quirks).
- **Luxury Modular Widgets (`Shift+Space` Hub)** — Economy Bar, Price Check, Map Check, Trade Whispers, Live Search Feed, Zone & Stopwatch, Stash Regex Builder, Chat Commands (1:1), Cheat Sheets, and Settings — draggable with positions persisted in pure-Go SQLite (`modernc.org/sqlite`).
- **Security First** — `POESESSID` is encrypted via **Windows DPAPI** (`CryptProtectData`), memory-cleared after use, and redacted in `log/slog`.
- **CLI Probe Tool (`poe2probe.exe`)** — test item parsing, stash regexes, active leagues, and economy snapshots straight from the terminal.

---

## Installation

Grab the latest release from **[GitHub Releases](https://github.com/GofMan5/poe2-luxury-helper/releases/latest)**:

1. **Compact Windows Installer (Recommended)** — `POE2LuxuryHelper-<version>-Setup.exe`
   - Built with **Inno Setup 6** (`LZMA2/ultra64`, no admin/UAC required, per-user install).
   - Includes Start Menu shortcut, optional Desktop icon, optional Launch on Startup, and clean Uninstall.
   - Upgrades keep your config, SQLite DB, and DPAPI secrets intact in `%APPDATA%\poe2-luxury-helper`.
2. **Portable ZIP** — `poe2-luxury-helper_<version>_windows_amd64.zip`
   - Extract anywhere and run `poe2overlay.exe`.
3. **Verify Integrity** — compare against `checksums.txt` (SHA-256) attached to every release.

### Automatic Updates

Release builds use **[`creativeprojects/go-selfupdate`](https://github.com/creativeprojects/go-selfupdate)** to check GitHub Releases automatically (non-blocking, 15s after start) or on demand from the System Tray (**Check for Updates**). Downloaded updates are **SHA-256 verified** against `checksums.txt` before atomically replacing `poe2overlay.exe`. Local `dev` builds never self-update.

> **Important:** Set Path of Exile 2 display mode to **Windowed Fullscreen (Borderless)** or **Windowed**. Windows prevents non-hooking overlays from drawing over Exclusive Fullscreen.

---

## Default Hotkeys

| Hotkey | Action |
| --- | --- |
| `Ctrl + D` | Price Check hovered item (auto-hide) |
| `Ctrl + Alt + D` | Pinned Price Check (stays open) |
| `Alt + W` | Open item on `poe2db.tw` |
| `Shift + Space` | Toggle Widget Hub |
| `F5` | `/hideout` (1:1 copy-only default) |
| `F9` | `/exit` (1:1 copy-only default) |
| `Ctrl + Alt + H` | **Panic Hide** — hide all overlays immediately |

Copy `configs/config.example.toml` to `configs/config.toml` to customize hotkeys, map hazard rules, league, opacity, and ToS copy mode (`manual` vs `hotkey`).

---

## ToS Safety & Disclaimer

- **Zero memory reading, zero DLL/code injection, zero DirectX hooking, zero client file modification.**
- **Strict 1 action per physical keypress** — no auto-flask, no auto-loot, no multi-action macros, no auto-buy.
- Safe `manual` copy mode reads only items you copied yourself; `chat_copy_only = true` by default.
- Read the full green/yellow/red compliance matrix: [docs/poe2/tos-compliance.md](docs/poe2/tos-compliance.md).

> *Not affiliated with or endorsed by Grinding Gear Games. Path of Exile 2 is a trademark of Grinding Gear Games. Third-party tools are always used at your own discretion.*

---

## Architecture

Modular monolith (**Ports & Adapters / Hexagonal**) with zero OS/UI dependencies inside `internal/domain/` and `internal/poe2/`:

```text
cmd/
  poe2overlay/       Thin desktop overlay entrypoint
  poe2probe/         CLI parser, regex & API diagnostic tool
internal/
  domain/            Pure Go models, events & port interfaces (stdlib only)
  poe2/              parser, statmatch, query, valuation, mapcheck, logparser, cheatsheets
  adapters/          trade2 (+ratelimit, live WS), economy (poe.ninja, poe2scout),
                     store/sqlite, secrets (DPAPI), platform/win32, input, overlay/ebiten, tray, updater
  app/               Manual constructor DI, lifecycle (errgroup + WaitGroup)
  obs/               slog with automatic secret redaction + optional dev pprof
packaging/inno/      Inno Setup 6 compact Windows installer script
docs/                Modular living architecture, API & ADR documentation
```

Deep dive: [docs/architecture/overview.md](docs/architecture/overview.md) • [docs/overlay/rendering-stack.md](docs/overlay/rendering-stack.md) • [docs/poe2/trade-api.md](docs/poe2/trade-api.md) • [docs/stack/libraries.md](docs/stack/libraries.md)

---

## Build from Source

Requires **Go 1.27+**. No C compiler needed for normal builds:

```powershell
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags="-s -w -H=windowsgui" -o bin/poe2overlay.exe ./cmd/poe2overlay
go build -trimpath -ldflags="-s -w" -o bin/poe2probe.exe ./cmd/poe2probe

# Run tests & vet
go vet ./...
go test -race -count=1 ./internal/poe2/... ./internal/adapters/trade2 ./internal/adapters/economy/... ./internal/adapters/store/sqlite

# Test CLI parser
Get-Content sample_item.txt -Raw | .\bin\poe2probe.exe -mode=parse
```

---

## Contributing & Security

- Contributions are welcome! See [CONTRIBUTING.md](CONTRIBUTING.md) and [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).
- Found a security issue (DPAPI, updater, secret leak)? Please read [SECURITY.md](SECURITY.md) — **do not** open a public issue.
- Project guide for AI agents & contributors: [AGENTS.md](AGENTS.md).

## License

Released under the [MIT License](LICENSE).
