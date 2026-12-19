# AGENTS.md — POE2 Luxury Helper

> Lean operational contract and living map for AI agents and contributors.
> **Do NOT turn this file into a monolith.** Put deep specs, payloads, and benchmarks in `docs/` and keep this file short, current, and scannable.

Before any Go coding, review, debugging, troubleshooting, or setup task, load the `samber/cc-skills-golang@golang-how-to` skill first — it routes to whichever other Go skills the task needs.

## Project Identity

- **Goal:** Ultra-fast, low-RAM, beautiful, ToS-safe **Path of Exile 2 (PoE2)** desktop overlay & trade helper written in **Go (`1.27+`, `CGO_ENABLED=0` core)**.
- **Target OS:** Windows 10/11 (primary, `amd64`), borderless windowed / windowed PoE2 client.
- **Status:** `Phase 1 — Exiled Exchange 2 Feature Port Implemented (Pure-Go Build + Tests)`
- **Module path:** `github.com/gofman5/poe2-luxury-helper`

## Non-Negotiable Rules (Guardrails)

1. **GGG ToS Safety (HARD STOP):**
   - Zero memory reading, zero DLL/code injection, zero DirectX hooking, zero client file modification.
   - Zero automation: strict **1 action per physical keypress**. No auto-flask, no auto-pickup, no automated multi-step macros, no auto-buy.
   - Never send synthetic `Ctrl+C` except in direct response to an explicit user-triggered hotkey (and document risk; see [tos-compliance.md](docs/poe2/tos-compliance.md)).
2. **Respect Rate Limits & Shared IP State:**
   - All `api/trade2` traffic MUST go through the adaptive, header-driven rate limiter (`X-Rate-Limit-*`, `Retry-After`). A 429 penalty locks the user's browser trade tabs too.
   - Always send an honest, descriptive `User-Agent` with contact info on GGG, `poe.ninja`, and `poe2scout` requests.
   - Never exceed 10 item IDs per `/api/trade2/fetch/` request.
3. **Secrets & Privacy:**
   - Never hardcode, commit, or log `POESESSID`, OAuth access/refresh tokens, or account identifiers.
   - Store credentials only via OS secure storage (Windows DPAPI / Credential Manager).
4. **Performance First:**
   - Target **< 80 MB RAM**, **< 0.5% idle CPU**, **0 GPU waste when hidden**, **instant (< 50 ms local) price-check popup**.
   - Prefer `CGO_ENABLED=0` pure-Go libraries unless a hard technical requirement justifies CGO (record an ADR first).
5. **Architecture Discipline:**
   - Domain and PoE2 parsing/pricing logic (`internal/domain/`, `internal/poe2/`) MUST NOT import Windows APIs or UI/rendering packages.
   - Wire dependencies manually via constructors in `internal/app/` (no global mutable state, no heavy DI container).
   - Keep `cmd/` entry points thin (flags, wiring, signal-aware `Run()`).

## Documentation Map (Read Only What You Need)

| Topic | File |
| --- | --- |
| Docs index & update matrix | [docs/README.md](docs/README.md) |
| Architecture, data flows, goroutines | [docs/architecture/overview.md](docs/architecture/overview.md) |
| Directory layout & package rules | [docs/architecture/project-layout.md](docs/architecture/project-layout.md) |
| Performance, RAM, CPU, GC budgets | [docs/architecture/performance-budget.md](docs/architecture/performance-budget.md) |
| Overlay rendering stack & Win32 flags | [docs/overlay/rendering-stack.md](docs/overlay/rendering-stack.md) |
| Overlay widgets, UX & hotkey FSM | [docs/overlay/ux-modules.md](docs/overlay/ux-modules.md) |
| Exiled Exchange 2 parity matrix | [docs/overlay/ee2-parity.md](docs/overlay/ee2-parity.md) |
| GGG ToS green/yellow/red matrix | [docs/poe2/tos-compliance.md](docs/poe2/tos-compliance.md) |
| Official `api/trade2`, WS, OAuth, limits | [docs/poe2/trade-api.md](docs/poe2/trade-api.md) |
| `poe.ninja`, `poe2scout`, `poe2db` APIs | [docs/poe2/community-apis.md](docs/poe2/community-apis.md) |
| Clipboard item text & `Client.txt` format | [docs/poe2/client-data.md](docs/poe2/client-data.md) |
| Curated Go 1.25+ libraries | [docs/stack/libraries.md](docs/stack/libraries.md) |
| Architecture Decision Records (ADRs) | [docs/decisions/](docs/decisions/) |

## Living Docs Update Protocol

Whenever you finish a meaningful change, update the affected doc **in the same task**:

- **New architectural choice or library swap** → add/update ADR in `docs/decisions/` and update [docs/stack/libraries.md](docs/stack/libraries.md).
- **PoE2 API endpoint, header, payload, or patch change** → update the relevant file under `docs/poe2/` (mark date/patch verified).
- **New overlay widget, hotkey, or Win32 quirk** → update `docs/overlay/`.
- **Measured RAM / CPU / latency / GC number** → record it in [docs/architecture/performance-budget.md](docs/architecture/performance-budget.md).
- **Project phase or major invariant change** → update `Status` and `Current Snapshot` in this `AGENTS.md`. Keep `AGENTS.md` under ~150 lines.

## Go Coding Standards (Quick Reminders)

- Go version: `1.25+` (`CGO_ENABLED=0` default). Check `go.mod` once initialized.
- Always propagate `context.Context` across HTTP, WebSocket, SQLite, and background workers.
- Structured logging via stdlib `log/slog` (redact secrets/cookies/tokens).
- Errors: wrap with `%w`, inspect with `errors.Is`/`errors.As`, never swallow errors silently.
- Tests: co-located `*_test.go`, golden fixtures in `testdata/` (especially real PoE2 clipboard & `Client.txt` dumps).
- Run `go test -race ./...` and `golangci-lint run` once code exists.

## Current Snapshot & Open Decisions

- **Phase:** 1 (Full EE2 core + Ebitengine luxury overlay + `poe2probe` CLI + `go-selfupdate` + Inno Setup 6 + CI/CD & Releases, pure-Go `CGO_ENABLED=0`)
- **Repository:** `https://github.com/GofMan5/poe2-luxury-helper` (MIT License)
- **Versioning rule:** Keep patch releases on `0.0.x` (`v0.0.1`, `v0.0.2`, ..., `v0.0.100`) until the user explicitly requests `0.1.0` or `1.0.0`.
- **Next Steps:**
  1. Smoke-test `v0.0.1` live over PoE2 Borderless Windowed (measure real idle RAM/CPU, DPI 100%/150%, click-through, `Ctrl+D`).
  2. Capture 25–40 real golden `testdata/` samples of PoE2 `Ctrl+C`, `Ctrl+Alt+C`, and `Client.txt` lines from current patch.
  3. Phase 2 polish: inline text inputs for custom regex/filters, local CDN item icon LRU cache, optional EN/RU parser dicts.
- **Open Decisions:**
  - Confirm `POESESSID` local DPAPI flow vs registering an official OAuth 2.1 app. See [trade-api.md](docs/poe2/trade-api.md).
  - Confirm whether to keep `Ebitengine v2` or add a `Gio` comparison branch after live PoE2 FPS/DWM measurement. See [ADR-0001](docs/decisions/0001-rendering-engine.md).
