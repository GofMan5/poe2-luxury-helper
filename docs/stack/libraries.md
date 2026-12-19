# Curated Go 1.25+ Libraries

Принцип отбора: **Standard Library First**, минимум зависимостей, активная поддержка, приоритет **`CGO_ENABLED=0` (pure Go)**. Каждая библиотека ниже решает конкретную задачу без оверхеда.

## 1. Графика / Оверлей / Desktop UI

| Задача | Рекомендация | Альтернативы и почему нет |
| --- | --- | --- |
| **Игровой оверлей (Кандидат A)** | `github.com/hajimehoshi/ebiten/v2` (`ebiten/v2`, `text/v2`, `vector`, Kage shaders) | Встроенные `ScreenTransparent` + `SetWindowMousePassthrough`, pure Go на Windows, шикарные GPU-эффекты. Нужно аккуратно усыплять при простое. |
| **Игровой оверлей (Кандидат B)** | `gioui.org` | Истинно event-driven (0% CPU/GPU в простое), pure Go. Нужен ручной Win32 `HWND` патч для click-through. Сравниваем в Phase 0 PoC! |
| **System Tray** | `github.com/gogpu/systray` | Pure Go FFI (zero CGO!), лёгкий. *Отклонено:* `getlantern/systray` (тяжёлый CGO на Linux/macOS и устаревший стек). |
| **Win32 Interop (`HWND`, DPI, foreground, DPAPI, share-mode file)** | `golang.org/x/sys/windows` | Официальный пакет Go, тонкий и быстрый, без сторонней магии. |
| **Global Hotkeys** | `golang.design/x/hotkey` | Простой кроссплатформенный API, работает на Windows без CGO. |
| **Clipboard (text/image)** | `golang.design/x/clipboard` | CGO-free на десктопе, удобное чтение/запись и watch. |

> **Отклонено для игрового оверлея:**
> - **Electron / Tauri:** огромный RAM (Electron) или не Go-стек (Tauri).
> - **Wails v3 / `jchv/go-webview2`:** ~150–400 MB RAM и известные конфликты прозрачности с click-through на Windows (подходит только как *отдельное* окно настроек/аналитики позже).
> - **`AllenDang/giu`:** тянет CGO + C++ ImGui и хуже подходит для премиального HUD-дизайна.

## 2. Сеть, Live WebSocket, Resilience & Rate Limiting

| Задача | Рекомендация | Примечание |
| --- | --- | --- |
| **HTTP Client** | stdlib `net/http` | Свой `http.Transport` с keep-alive, gzip/br, таймаутами и middleware `User-Agent` + `ETag` + `ratelimit`. Никаких тяжёлых REST-обёрток не нужно! |
| **WebSocket (`api/trade2/live`)** | `github.com/coder/websocket` | Бывший `nhooyr.io/websocket`. Context-first, лёгкий, отлично отменяется и закрывается. *Лучше* старого `gorilla/websocket`. |
| **Дедупликация запросов** | `golang.org/x/sync/singleflight` + `errgroup` | Официальный Go пакет: предотвращает дублирующие вызовы `stats`/`poe.ninja` и чисто завершает горутины. |
| **Rate limiting (локальный базовый слой)** | `golang.org/x/time/rate` (или свой header-driven sliding window) | Для `api/trade2` обязателен **наш** адаптивный парсер `X-Rate-Limit-*` ([ADR-0003](../decisions/0003-rate-limit-engine.md)); `x/time/rate` отлично подходит для `poe.ninja`/`poe2scout` и локальных лимитов. |
| **Retries / Circuit Breaker** | Свой короткий middleware **или** `github.com/failsafe-go/failsafe-go` | Если понадобятся сложные политики (retry + circuit breaker + timeout + fallback) — `failsafe-go` лучший современный выбор. Для MVP часто хватает 40 строк retry с jitter + `Retry-After`. |

## 3. Хранилище, Кеш, Секреты, Конфиг

| Задача | Рекомендация | Примечание |
| --- | --- | --- |
| **Локальная БД (snapshot, static data, история сделок)** | `modernc.org/sqlite` | **100% pure Go (`CGO_ENABLED=0`)**, WAL mode, без MinGW/GCC! *Отклонено:* `mattn/go-sqlite3` (требует CGO). |
| **In-memory cache (иконки, hot lookups, negative cache)** | `github.com/samber/hot` | TinyLFU / S3FIFO / LRU + TTL + sharding, если кеш вырастет. Для immutable снимков экономики сначала используем `atomic.Pointer`! |
| **Безопасное хранение `POESESSID` / OAuth tokens** | Windows DPAPI (`golang.org/x/sys/windows` `CryptProtectData`) или `github.com/zalando/go-keyring` | Шифруется ключом текущего пользователя Windows, никогда не попадает в config TOML. |
| **Конфиг файл** | `github.com/pelletier/go-toml/v2` | Чистый, быстрый, человекочитаемый TOML (`config.toml`). *Не нужен* тяжёлый `viper`, если нет 5 слоёв ENV/etcd/consul. |
| **JSON** | stdlib `encoding/json` | В Go 1.25 `encoding/json/v2` ещё под `GOEXPERIMENT=jsonv2` — не включаем по умолчанию, держим stdlib. |

## 4. Логирование, Тестирование, Качество

| Задача | Рекомендация | Примечание |
| --- | --- | --- |
| **Структурированные логи** | stdlib `log/slog` | Zero deps, пишем тонкий `slog.Handler` для маскировки `POESESSID` / токенов + ротация лог-файла (`gopkg.in/natefinch/lumberjack.v2`, опционально). |
| **Тест-ассерты** | `github.com/stretchr/testify` (`require` / `assert`) | Стандарт Go для читаемых table-driven тестов (или чистый stdlib `testing`). |
| **Concurrency / Timer тесты** | stdlib `testing/synctest` (Go 1.25!) | Идеально для детерминированного тестирования `ratelimit`, debouncer и reconnect без `time.Sleep`! |
| **Линтер** | `golangci-lint` (v2) | `errcheck`, `govet`, `staticcheck`, `revive`, `gosec`, `gocritic`, `bodyclose`, `noctx`. |
| **Безопасность зависимостей** | `govulncheck` | Проверка достижимости CVE по графу вызовов. |

## 5. Опционально для следующих фаз (НЕ тянуть в Phase 0/1)
- **Нечёткий поиск модов / Command Palette:** `github.com/sahilm/fuzzy` (крошечная zero-dep либа для мгновенного fuzzy-фильтра).
- **Генерация клиента из `poe2scout` OpenAPI v1:** `github.com/ogen-go/ogen` (через `go tool` директиву в `go.mod`, если число эндпоинтов вырастет > 8).
- **Аудио-уведомления Live Search / Trade Whisper:** `github.com/ebitengine/oto/v3` (если уже используем Ebitengine — единая экосистема, pure Go!).

| **Auto-updater (GitHub Releases)** | `github.com/creativeprojects/go-selfupdate` | Готовая зрелая библиотека с SHA-256 проверкой `checksums.txt`, semver и атомарной заменой `.exe` на Windows (без самописного апдейтера!). |
| **Compact Windows Installer** | **Inno Setup 6** (`packaging/inno/poe2-luxury-helper.iss`) | Предустановлен на GitHub Actions `windows-latest`, `LZMA2/ultra64`, per-user без UAC, сохраняет пользовательские данные при апгрейде. |

> **Закреплено в `go.mod` (`go 1.27.0`, `CGO_ENABLED=0`):**
> `ebiten/v2 v2.10.7`, `coder/websocket v1.8.17`, `modernc.org/sqlite v1.64.0`, `gogpu/systray v0.4.2` (fluent `systray.New()` + `SetIcon(png)` API), `golang.design/x/hotkey v0.6.6`, `golang.design/x/clipboard v0.11.0` (context-first `Read(ctx, fmt)` / `Write(ctx, fmt, buf)` API), `creativeprojects/go-selfupdate v1.7.2`, `go-toml/v2 v2.4.3`, `x/sys v0.51.0`, `x/sync v0.25.0`, `x/time v0.16.0`, `x/image v0.49.0`, `testify v1.12.1`.

> **Правило:** перед добавлением любой новой зависимости проверять её через `godig` (`versions`, `imported-by`, `licenses`, `vulns`) и записывать в эту таблицу.
