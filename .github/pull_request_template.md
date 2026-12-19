## Summary
- What changed and why?

## Checklist
- [ ] Respects GGG ToS (no memory reading, no DLL injection, strictly 1 action per physical keypress)
- [ ] No secrets, `POESESSID`, `.db`, `.exe`, or personal `config.toml` committed
- [ ] `go vet ./...` passes
- [ ] `go test -race -count=1 ./internal/poe2/... ./internal/adapters/trade2 ./internal/adapters/economy/... ./internal/adapters/store/sqlite` passes
- [ ] `CGO_ENABLED=0 go build ./cmd/poe2overlay ./cmd/poe2probe` passes
- [ ] Relevant living docs in `docs/` (or `AGENTS.md`) updated if architecture, API, or UX changed
