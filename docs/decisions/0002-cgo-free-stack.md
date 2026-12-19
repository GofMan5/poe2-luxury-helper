# ADR-0002: CGO-Free Pure-Go Core (`CGO_ENABLED=0`)

- **Status:** Accepted
- **Date:** 2026-12-19

## Context

Разработка на Windows часто страдает от настройки MinGW/GCC, проблем с кросс-компиляцией, утяжелённой линковки и сложных падений на границе C/Go.

## Decision

Весь основной стек компилируется с **`CGO_ENABLED=0`**:
- SQLite: `modernc.org/sqlite` (вместо `mattn/go-sqlite3`)
- Win32: `golang.org/x/sys/windows`
- Tray: `github.com/gogpu/systray`
- Hotkeys & Clipboard: `golang.design/x/hotkey`, `golang.design/x/clipboard`
- WebSocket: `github.com/coder/websocket`
- Renderer: `Ebitengine v2` (purego на Windows) или `Gio UI`

## Consequences

- **Плюсы:** мгновенная сборка `go build` без компилятора C, воспроизводимые релизные бинарники, простая диагностика с `-race` там где поддерживается, меньше поверхности безопасности.
- **Минусы:** `modernc.org/sqlite` чуть медленнее C-версии на гигантских bulk-транзакциях (для локального кеша на десятки тысяч строк разница незаметна, < 1 ms).
- **Исключение:** переход на CGO допустим только при измеримом критическом блокере (оформляется отдельным ADR).
