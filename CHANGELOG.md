# Changelog

All notable changes to **POE2 Luxury Helper** will be documented in this file.
Format based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), adhering to [Semantic Versioning](https://semver.org/).

## [0.0.4] - 2026-12-19

### Fixed
- **CRITICAL — Overlay unclickable / static under `WS_EX_NOACTIVATE`:** Added `SWP_FRAMECHANGED | SWP_ASYNCWINDOWPOS` flush inside `win32.SetClickThrough` so Windows refreshes its hit-test cache immediately when flipping `WS_EX_TRANSPARENT`, and added physical `VK_LBUTTON` (`GetAsyncKeyState`) edge-detection inside `OverlayHost.Update()` so buttons & dragging always respond.
- **CRITICAL — `poe2overlay.exe` staying alive after Quit:** Added bounded shutdown timeouts (`2s` for `g.Wait()`, `1.5s` for `bgWG.Wait()`) so a blocked `gogpu/systray` OS message loop never creates a zombie process, plus explicit `release(); os.Exit(0)` on clean exit.
- **CRITICAL — Staged `SendInput` copy timing:** `SendSingleCopyShortcut` now sleeps 12 ms between modifier-down, `C` down/up, and modifier-up so PoE2/DirectX never drops `Ctrl+Alt+C` / `Ctrl+C`.
- **Russian PoE2 client support (`language=ru`):** Added Russian item header, rarity, class, requirement, property, and flag parsing (`Класс предмета:`, `Редкость:`, `Уровень предмета:`, `Качество:`, `Размер стопки:`, `Требования:`, `Осквернено`, etc.) with unit tests, plus sanitized first-line parse-failure logging.
- **Installer clean upgrade:** Bumped Inno Setup to `CloseApplications=force` and added `InitializeSetup` cleanup for stale older `poe2overlay.exe` instances (`v0.0.1`/`v0.0.2`).

## [0.0.3] - 2026-12-19

### Fixed
- **CRITICAL — Full black screen on drag/hover:** Replaced Ebitengine `SetWindowMousePassthrough` toggling (whose GLFW Windows impl strips `WS_EX_LAYERED` when `LWA_ALPHA` is unset, turning the entire screen solid black until clicking empty space) with `win32.SetClickThrough`, which flips ONLY `WS_EX_TRANSPARENT` while keeping `WS_EX_LAYERED | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE` intact.
- **CRITICAL — Hidden Windows taskbar & Alt+Tab z-order fight:** Sized the overlay to `screenW x (screenH - 1)` so DWM never treats it as fullscreen-exclusive, demoted `HWND_TOPMOST` on `HideWindow`, removed `overrideShow` fighting Alt+Tab (only explicit tray clicks open on desktop), and switched `FindOverlayHWND` to PID-scoped `EnumWindows` plus a `Local\POE2LuxuryHelper_SingleInstance` mutex.
- **Focus-gated hotkeys (PoE2 only):** `hotkey.Manager` now registers OS hotkeys strictly while Path of Exile 2 is the foreground window and unregisters them immediately on Alt+Tab/desktop, with 350 ms auto-repeat debounce and live hot-reload.
- **WASD movement safety:** Added `WASD-Safe` default hotkey preset (`Ctrl+E` / `Ctrl+Alt+E` / `Alt+Q`), read-only `WaitKeysUp` settle for `W`/`A`/`S`/`D`, hardware scan codes via `MapVirtualKeyW`, and `BuildCopySequence` that preserves physically held `Ctrl`/`Alt` modifiers instead of releasing them mid-chord.
- **Price Check reliability:** Added `Ctrl+Alt+C` → `Ctrl+C` fallback, diagnostic logging, smart top-3 mod selection for initial Rare searches (instead of an overly strict 6-mod AND), auto live search whenever local economy cache misses, and fixed `a.cfg.General.League` data race + `poe2scout` Exalt/Divine conversion.
- **GUI log reliability:** `obs.bestEffortMultiWriter` writes to `%APPDATA%\poe2-luxury-helper\poe2overlay.log` first and never aborts on an invalid `-H=windowsgui` `os.Stderr` handle.
- **Persistent user config path:** Default `-config` now resolves to `%APPDATA%\poe2-luxury-helper\config.toml` and Settings save atomically via `app.SaveConfig`.

### Changed
- **Codex / ChatGPT Dark-Gray Redesign:** Switched default palette to matte dark gray (`#171717` / `#212121` / `#2f2f2f`, `#10a37f` emerald accent), trimmed startup clutter to just the compact Economy pill, and matched the system tray icon.
- **Full Appearance & Hotkey Settings:** Live theme switcher (`Codex` / `Slate` / `Obsidian`), 6 accent swatches, Font Size (`85–140%`), UI Scale (`85–135%`), Opacity (`55–100%`), `WASD`/`Classic` hotkey preset toggle, `In-Game Only`, `Hide on Alt+Tab`, `Copy Mode`, and trade status filter.

### Added
- Unit tests across `win32` (pure copy/bounds), `hotkey` (focus gating & debounce), `overlay/ebiten` (themes, scaling, defaults, Alt+Tab), `app` (config round-trip, price check, settings, race), `economy/resolver`, `poe2scout`, `trade2`, `logtail`, `obs`, `secrets` (DPAPI), `domain`, `cheatsheets`, `tray`, and `version`.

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
