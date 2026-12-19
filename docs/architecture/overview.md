# Architecture Overview

## Выбранный стиль

**Modular Monolith с Hexagonal Architecture (Ports & Adapters)** + ручной Constructor DI в `internal/app/`.
Обоснование см. в [ADR-0004](../decisions/0004-architecture-style.md).

Почему именно так:
- Это desktop-приложение с одним бинарником, без сетевых микросервисов и лишней распределённой сложности.
- В то же время жёсткие границы между **ядром (PoE2 domain/parsing/pricing)** и **адаптерами (Win32, Renderer, HTTP/WS, SQLite, Client.txt)** позволяют:
  - заменить графический движок (`Ebitengine` ↔ `Gio` ↔ `Direct2D`) без переписывания бизнес-логики;
  - тестировать парсер, матчер модов, rate limiter и расчёт цен на чистых unit-тестах и golden-фикстурах;
  - не тащить Win32-зависимости в кроссплатформенную логику.

## Высокоуровневая схема

```mermaid
flowchart LR
    subgraph OS["Windows OS & PoE2 Client"]
        POE["PoE2 Window<br/>(Borderless/Windowed)"]
        LOG["Client.txt<br/>(read-only tail)"]
        CLIP["Clipboard<br/>(Ctrl+C / Ctrl+Alt+C)"]
        HK["Global Hotkeys"]
    end

    subgraph Core["POE2 Luxury Helper (Go 1.25+, CGO_ENABLED=0)"]
        subgraph In["Input Adapters"]
            TAIL["logtail"]
            HOTKEY["hotkeymgr"]
            CLIPR["clipboard"]
            WIN["winhost<br/>(foreground, rect, DPI)"]
        end

        subgraph App["Application Layer (event bus + use cases)"]
            BUS["Typed Event Bus<br/>(non-blocking channels)"]
            PC["PriceCheckService"]
            TR["TradeMonitorService"]
            LS["LiveSearchService"]
            ZN["SessionTrackerService"]
            EC["EconomySyncService"]
        end

        subgraph Domain["Domain (pure Go, zero UI/OS deps)"]
            ITEM["itemparser & AST"]
            MOD["statmatcher (fuzzy/hash)"]
            VAL["valuation & currency conv"]
            QRY["tradequery builder"]
        end

        subgraph Out["Output Adapters"]
            T2["trade2 HTTP/WS<br/>(adaptive rate limiter)"]
            NINJA["poe.ninja client"]
            SCOUT["poe2scout client"]
            DB["SQLite cache<br/>(modernc.org/sqlite)"]
            OVR["Overlay Host<br/>(Renderer interface)"]
            TRAY["System Tray"]
        end
    end

    LOG --> TAIL --> BUS
    HK --> HOTKEY --> BUS
    CLIP --> CLIPR --> BUS
    POE -.rect/focus.-> WIN --> BUS

    BUS --> PC & TR & LS & ZN
    PC --> ITEM --> MOD --> QRY
    PC --> VAL
    EC --> NINJA & SCOUT --> DB
    QRY --> T2 --> DB
    LS --> T2
    PC & TR & LS & ZN & EC --> OVR
    TRAY -.control.-> App
```

## Потоки данных

### 1. Instant Price Check (критический путь)
1. Пользователь наводит курсор на предмет в PoE2 и нажимает хоткей (например `Ctrl+D`).
2. `hotkeymgr` публикует событие (при включённом режиме ручного чтения предварительно убеждается, что PoE2 в фокусе).
3. `clipboard` читает текст предмета (с `Ctrl+Alt+C` для продвинутых тиров/префиксов/суффиксов или `Ctrl+C` fallback).
4. `itemparser` парсит сырой текст в доменную структуру `Item` (zero network, < 1 ms).
5. **Fast Path (< 10–30 ms):** немедленный показ карточки оверлея с локальной оценкой (unique/currency/gem/fragment/waystone) из **in-memory/SQLite кеша** (`poe.ninja` + `poe2scout`).
6. **Deep Path (по клику или для rare-шмота):** `statmatcher` маппит строки модов на ID из `api/trade2/data/stats` → `tradequery` строит JSON → `trade2` через **adaptive rate limiter** делает `POST search` + `GET fetch` (до 10 ID) → карточка плавно дорисовывает реальные листинги (включая `securable` / merchant buyout).

### 2. Live Search Stream
1. Пользователь запускает сохранённый/созданный поиск.
2. `LiveSearchService` открывает `wss://www.pathofexile.com/api/trade2/live/poe2/{league}/{queryID}` через `coder/websocket`.
3. Приходящие item ID батчатся (макс. 10 за запрос) с дебаунсом (например 250–500 ms) и пропускаются через общий `trade2` rate limiter.
4. Результаты пушатся в компактный toast-feed оверлея (клик — открыть/скопировать, без автопокупки!).

### 3. `Client.txt` Session & Trade Feed
1. `logtail` читает только новые байты с конца `Client.txt` (seek to EOF на старте, устойчивость к ротации/перезаписи файла).
2. Парсит переходы между зонами (`You have entered ...`) и входящие/исходящие шёпоты/торговые события.
3. Публикует типизированные события в `Event Bus` → обновляет компактный HUD трекера карт/таймера и очередь торговых уведомлений.

### 4. Background Economy Sync
1. Стартует при запуске (сразу читает последний снимок из SQLite, чтобы старт был мгновенным).
2. Периодически обновляет `poe.ninja` (учитывая ETag и обновление ~раз в час) и `poe2scout` (10–15 мин интервал) с `singleflight`, чтобы не дублировать запросы.
3. Атомарно меняет read-only snapshot (`atomic.Pointer[EconomySnapshot]`) — оверлей читает цены **без мьютексов (lock-free)**.

## Модель горутин и lifecycle

Все фоновые горутины управляются одним корневым `context.Context` и `errgroup.Group`:

| Горутина / Группа | Назначение | Backpressure / Остановка |
| --- | --- | --- |
| `main` (OS thread locked!) | Цикл окна оверлея и Win32 message pump (`runtime.LockOSThread()`) | Закрытие окна / cancel root ctx |
| `tray` | Системный трей (`gogpu/systray`) | `Quit()` по root ctx |
| `winwatch` | Отслеживание foreground HWND, rect и режима окна PoE2 (200–500 ms или WinEvent hook) | Cancel ctx; pause rendering если PoE2 не активен |
| `hotkey` | Обработка глобальных хоткеев | Bounded channel (drop stale duplicates) |
| `logtail` | Инкрементальное чтение `Client.txt` | Cancel ctx; чистый close дескриптора |
| `economy-sync` | Плановый sync `poe.ninja` / `poe2scout` / `trade2/data/*` | `time.Ticker` + `singleflight` + HTTP timeout |
| `trade-worker` | Очередь HTTP запросов `trade2` через rate limiter | Priority queue (Interactive PriceCheck > LiveSearch > Prefetch) |
| `live-ws-*` | По 1 горутине на активный Live Search WebSocket | Reconnect с jitter backoff, лимит активных сокетов |

> **Инвариант:** UI/render поток **никогда** не делает сетевых, дисковых или тяжёлых regex-операций. Только читает immutable snapshot и отправляет команды в bounded каналы.
