# Exiled Exchange 2 → POE2 Luxury Helper Parity Matrix

Матрица переноса функционала **Exiled Exchange 2** (`Kvan7/Exiled-Exchange-2`) на нашу архитектуру Go (`CGO_ENABLED=0`).

| Фича EE2 | Наш модуль (Go) | Статус | Примечания |
| --- | --- | --- | --- |
| **Price Check (`Ctrl+D`)** | `internal/poe2/parser`, `statmatch`, `query`, `valuation`, `internal/adapters/overlay/ebiten/widgets.go` | ✅ Реализовано | Fast path из кеша + live `api/trade2`, `securable` статус |
| **Pinned Price Check (`Ctrl+Alt+D`)** | `internal/app/app.go`, `ebiten/host.go` | ✅ Реализовано | Кнопка Pin/Unpin, авто-позиционирование у курсора |
| **Advanced Item Copy (`Ctrl+Alt+C`)** | `internal/poe2/parser/parser.go` | ✅ Реализовано | Префиксы/суффиксы, тиры `T1..Tn`, теги, диапазоны и `%` ролла |
| **Pseudo Stats** | `internal/poe2/statmatch/matcher.go` | ✅ Реализовано | Total Ele Res, Total Res, Attributes, Life, Mana |
| **Weapon DPS / Defences / Waystone Stats** | `internal/poe2/parser/parser.go` | ✅ Реализовано | Phys/Elem/Chaos/Total DPS, Q20 norm, AR/EV/ES/Spirit, T1..T16 |
| **Trade2 Async / `securable` Search** | `internal/poe2/query/builder.go`, `adapters/trade2/client.go` | ✅ Реализовано | Чанки ≤ 10 ID, header-driven rate limiter |
| **Live Search WebSocket** | `internal/adapters/trade2/live.go`, `WidgetLiveFeed` | ✅ Реализовано | `coder/websocket`, jitter reconnect, debounce batch |
| **poe.ninja / poe2scout Economy** | `internal/adapters/economy/*` | ✅ Реализовано | ETag, fallback, `singleflight`, `atomic.Pointer` |
| **Map / Waystone Check** | `internal/poe2/mapcheck/mapcheck.go`, `WidgetMapCheck` | ✅ Реализовано | Danger/Warn/Good правила + анти-хазард regex |
| **Stash Regex Builder** | `internal/poe2/mapcheck`, `WidgetStashRegex` | ✅ Реализовано | Компактные regex пресеты, копирование в 1 клик |
| **Client.txt Watcher & Trade Whispers** | `internal/poe2/logparser`, `adapters/input/logtail`, `WidgetTradeWhisper` | ✅ Реализовано | `FILE_SHARE_*`, EOF seek, ротация, `@From` & PoE2 EA quirks |
| **Chat Commands (`F5`/`F9`/`@last`)** | `internal/app/app.go`, `WidgetChatCommands` | ✅ Реализовано (ToS-safe) | 1:1 действие, безопасный режим copy-only по умолчанию |
| **Open Item Wiki (`Alt+W`)** | `internal/poe2/query.WikiURL`, `win32.OpenURL` | ✅ Реализовано | Открывает `poe2db.tw` по предмету |
| **Widget Hub (`Shift+Space`) & Drag/Pin** | `ebiten/host.go`, `ebiten/widgets.go`, `store/sqlite` | ✅ Реализовано | Сохранение позиций виджетов в SQLite |
| **Cheat Sheets** | `internal/poe2/cheatsheets/sheets.go`, `WidgetCheatSheet` | ✅ Реализовано | Резисты/эйлменты, Waystone тиры, хоткеи |
| **Stopwatch & Zone Tracker** | `ebiten/widgets.go` (`WidgetStopwatch`) | ✅ Реализовано | Текущая зона из `Client.txt`, Start/Pause/Reset |
| **Settings & DPAPI `POESESSID`** | `adapters/secrets/dpapi_windows.go`, `WidgetSettings` | ✅ Реализовано | Шифрование DPAPI, маскировка в `slog` |
| **System Tray** | `internal/adapters/tray/tray.go` | ✅ Реализовано | Pure-Go `gogpu/systray` с процедурной иконкой |
| **Panic Hide (`Ctrl+Alt+H`)** | `internal/app/app.go`, `ebiten/host.go` | ✅ Реализовано | Мгновенно скрывает все виджеты и `SW_HIDE` |
| **CLI Probe (`poe2probe`)** | `cmd/poe2probe/main.go` | ✅ Реализовано | Тест парсера, regex, живых API и rate headers |
| **Ctrl+MouseWheel stash scrolling** | — | ⏳ План | Оставлено на отдельный ToS-аудит (низкоуровневый input hook) |
| **Полноценный визуальный редактор фильтров / regex с UI-полями ввода** | — | ⏳ Phase 2 | Сейчас пресеты + переключение модов/статусов кликом |
| **Auto-updater & иконки предметов из CDN** | — | ⏳ Phase 2 | Локальный LRU-кеш иконок + проверка релизов GitHub |
| **Локализованные словари EN/RU/KR для парсера** | — | ⏳ Phase 2 | Парсер ориентирован на EN клиент (стандарт трейда) |
| **Реальные golden-фикстуры из текущего патча PoE2** | `testdata/` | ⏳ Phase 2 | Нужен сбор 25–40 реальных дампов `Ctrl+C`/`Ctrl+Alt+C`/`Client.txt` |
