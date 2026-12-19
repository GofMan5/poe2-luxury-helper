# Contributing to POE2 Luxury Helper

Thanks for helping make Path of Exile 2 overlays faster, cleaner, and safer!

## Ground Rules

1. **GGG ToS First:** No memory reading, no DLL/code injection, no DirectX hooking, and strictly **1 action per physical keypress**.
2. **Pure-Go Core:** Prefer `CGO_ENABLED=0` dependencies. Any CGO addition requires an ADR in `docs/decisions/`.
3. **Architecture Boundaries:** `internal/domain/` and `internal/poe2/` must NOT import Windows APIs, UI, SQLite, or HTTP packages.
4. **Living Docs:** Keep `docs/` and `AGENTS.md` updated in the same PR when changing architecture, API behavior, widgets, or libraries.

## Local Workflow

```powershell
# Vet & race-tested core
go vet ./...
go test -race -count=1 ./internal/poe2/... ./internal/adapters/trade2 ./internal/adapters/economy/... ./internal/adapters/store/sqlite

# Pure-Go release build check
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags="-s -w -H=windowsgui" -o bin/poe2overlay.exe ./cmd/poe2overlay
go build -trimpath -ldflags="-s -w" -o bin/poe2probe.exe ./cmd/poe2probe
```

## Golden Fixtures Needed!

Real sanitized PoE2 `Ctrl+C`, `Ctrl+Alt+C`, and `Client.txt` samples from the current patch are one of the highest-impact contributions. Please strip account/personal details and never include `POESESSID`.

## Commit Style

Use concise Conventional Commits (`feat:`, `fix:`, `docs:`, `perf:`, `chore:`, `test:`).
