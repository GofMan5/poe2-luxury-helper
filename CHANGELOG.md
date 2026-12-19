# Changelog

All notable changes to **POE2 Luxury Helper** will be documented in this file.
Format based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), adhering to [Semantic Versioning](https://semver.org/).

## [0.0.2] - 2026-12-19

### Fixed
- **CRITICAL — Overlay invisible/hung on frame 1:** Removed synchronous `SetWindowPos` from Ebitengine `Update()` (which deadlocked GLFW on Windows and left the overlay `Vis=False` with missing `WS_EX_NOACTIVATE`/`WS_EX_TOOLWINDOW`). Styled asynchronously via `SWP_ASYNCWINDOWPOS` + `ShowWindowAsync` + `InitUnfocused: true`; verified live `Vis=True` & `ExStyle=0x80800B8` at `2560x1080`.
- **CRITICAL — `poe.ninja` live PoE2 schema:** Fixed `items[]` top-level array parsing (`image` field), `core.primary = "divine"` + `core.rates` conversion, expanded to all 13 live HTTP-200 exchange categories (642 items synced live), and removed dead 404 `stash` calls.
- **CRITICAL — `poe2scout` required `?category=` parameter** and now pulls accurate league rates from `/{realm}/Leagues`.
- **Auto-detect active PoE2 challenge league:** Default `league = "auto"` selects the live challenge league (e.g., `Conquerors of Wraeclast`) instead of empty `Standard`.
- **Persistent file logging for GUI builds:** Writes structured logs to `%APPDATA%\poe2-luxury-helper\poe2overlay.log` with automatic secret redaction.
- **More reliable `Ctrl+D` copy:** Polls clipboard up to 240 ms after `Ctrl+Alt+C` instead of a blind 65 ms sleep, and calls `debug.FreeOSMemory()` after loading 9,489 trade2 stats.
- **Economy bar readability:** Displays `1 div = X ex | 1 div = Y c`.

## [0.0.1] - 2026-12-19

### Added
- **Architecture & Living Docs:** Modular Hexagonal (Ports & Adapters) Go layout, `AGENTS.md`, ADRs (`0001`–`0004`), PoE2 Trade2/Community/Client.txt/ToS specs, and Exiled Exchange 2 parity matrix.
- **PoE2 Core (`internal/poe2/`):** Clipboard parser (`Ctrl+C` & `Ctrl+Alt+C` with prefixes/suffixes/tiers/ranges, weapon DPS + Q20 norm, AR/EV/ES/Spirit, Waystones, Currency, Gems), fast `statmatch` + pseudo-stats, `trade2` query builder (`securable`/`available`/`online`/`any`), IQR valuation + price-fix detector, Waystone danger check + stash regex generator, `Client.txt` log parser, and built-in cheat sheets.
- **Adapters (`internal/adapters/`):** Header-driven multi-scope `api/trade2` adaptive rate limiter, chunked `/fetch/` (≤ 10 IDs), `coder/websocket` Live Search watcher, `poe.ninja` (ETag/304) + `poe2scout` economy resolver with `atomic.Pointer` snapshots, pure-Go `modernc.org/sqlite` persistence, Windows DPAPI credential store, Win32 overlay/DPI/logtail helpers, global hotkeys, and pure-Go `gogpu/systray`.
- **Luxury Overlay (`internal/adapters/overlay/ebiten/`):** Transparent click-through Ebitengine v2 overlay (`WS_EX_TOPMOST | WS_EX_TOOLWINDOW | WS_EX_LAYERED | WS_EX_NOACTIVATE`), `auto_hide_on_blur`, draggable widgets with SQLite layout persistence, and 11 widgets + expiring toasts.
- **Packaging, Auto-Updates & CI/CD:** `creativeprojects/go-selfupdate` with SHA-256 `checksums.txt` verification, compact Inno Setup 6 Windows installer (`LZMA2/ultra64`, per-user), `poe2probe` CLI, GitHub Actions CI (`vet`, `-race`, `golangci-lint`, `govulncheck`, installer compile check), Release workflow, Dependabot, and open-source templates.

### Fixed (Pre-Release Review)
- Dual-scope (`ip,account`) rate-limit double-counting and negative header validation.
- Concurrent `etags` map access and `304 Not Modified` handling in `poe.ninja` client.
- Restoring persisted widget layouts from SQLite and cloning snapshot slices to prevent backing-array races.
- Guarding stale async Live `trade2` search responses with monotonic `searchSeq` and tracking background goroutines with `sync.WaitGroup` before closing SQLite.
- Enforcing `auto_hide_on_blur`, DPI-consistent click-through coordinates, multi-range `Ctrl+Alt+C` parsing, and DPAPI plaintext memory zeroing (`clear`).
