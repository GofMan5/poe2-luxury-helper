# Documentation Index

Документация разбита на небольшие тематические модули, чтобы её было легко читать, ревьюить и поддерживать актуальной.

## Структура

### Architecture (`docs/architecture/`)
- [overview.md](architecture/overview.md) — гексагональная архитектура (modular monolith), потоки данных, модель конкурентности и lifecycle.
- [project-layout.md](architecture/project-layout.md) — целевая файловая структура Go (`cmd/`, `internal/`, `testdata/`, `configs/`), правила зависимостей между пакетами.
- [performance-budget.md](architecture/performance-budget.md) — измеримые бюджеты RAM/CPU/FPS/GC/латентности и приёмы оптимизации Go + overlay.

### Overlay (`docs/overlay/`)
- [rendering-stack.md](overlay/rendering-stack.md) — сравнение Ebitengine, Gio, Win32 Direct2D, `giu`, Wails v3 / WebView2; Win32-флаги прозрачности, click-through и DPI.
- [ux-modules.md](overlay/ux-modules.md) — модули оверлея (Price Check, Trade Whisper, Live Search, Craft/Tier Helper, Economy Bar, Zone Tracker, Cheat Sheets) и FSM фокуса/хоткеев.
- [ee2-parity.md](overlay/ee2-parity.md) — матрица переноса функционала Exiled Exchange 2 на нашу Go-архитектуру (что готово и что в Phase 2).

### PoE2 Domain & APIs (`docs/poe2/`)
- [tos-compliance.md](poe2/tos-compliance.md) — правила GGG ToS: зелёная / жёлтая / красная зоны, требования к дизайну.
- [trade-api.md](poe2/trade-api.md) — `api/trade2`, async merchant / `securable`, fetch limit 10, Live Search WS, динамические `X-Rate-Limit-*`, `POESESSID` vs OAuth 2.1.
- [community-apis.md](poe2/community-apis.md) — `poe.ninja` PoE2 API, `poe2scout` OpenAPI v1, `poe2db`, цепочка fallback и кеширование.
- [client-data.md](poe2/client-data.md) — парсинг буфера обмена (`Ctrl+C` и `Ctrl+Alt+C`) и стриминг `Client.txt` (зоны, шёпоты, нюансы PoE2).

### Stack (`docs/stack/`)
- [libraries.md](stack/libraries.md) — отобранные Go 1.25+ библиотеки, причины выбора и отклонённые альтернативы.

### Decisions (`docs/decisions/`)
- [0001-rendering-engine.md](decisions/0001-rendering-engine.md) — выбор графического движка оверлея (почему не WebView2/Wails как основной игровой слой).
- [0002-cgo-free-stack.md](decisions/0002-cgo-free-stack.md) — ставка на `CGO_ENABLED=0` ядро.
- [0003-rate-limit-engine.md](decisions/0003-rate-limit-engine.md) — адаптивный header-driven rate limiter + multi-source economy fallback.
- [0004-architecture-style.md](decisions/0004-architecture-style.md) — модульный монолит (Ports & Adapters) + ручной constructor DI.

## Матрица обновлений (когда что править)

| Событие | Какие файлы обновить |
| --- | --- |
| Поменялся эндпоинт/JSON/лимит PoE2 | `docs/poe2/trade-api.md` или `community-apis.md` (обновить дату проверки) |
| Добавлен новый тип предмета/мода в парсер | `docs/poe2/client-data.md` + фикстура в `testdata/` |
| Изменились правила или прецедент GGG ToS | `docs/poe2/tos-compliance.md` + `AGENTS.md` (если меняет guardrails) |
| Добавлена/заменена библиотека | `docs/stack/libraries.md` + новый ADR при архитектурном влиянии |
| Проведён бенчмарк / замер памяти или FPS | `docs/architecture/performance-budget.md` |
| Новый оверлей-виджет или хоткей | `docs/overlay/ux-modules.md` |
| Принято крупное техническое решение | Новый `docs/decisions/000X-<slug>.md` (формат: Context / Decision / Consequences / Alternatives) |
| Изменился этап проекта или ключевые задачи | `AGENTS.md` (`Current Snapshot & Open Decisions`) |

> **Правило размера:** если любой файл перерастает ~250–300 строк, разбивай его по подтемам вместо раздувания монолита.
