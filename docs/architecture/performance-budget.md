# Performance Budget & Optimization Strategy

Оверлей запускается **поверх тяжёлой игры (PoE2)**. Главная цель — чтобы игрок физически **не ощущал** его присутствия: ни просадок 1% low FPS, ни лишней памяти, ни заиканий от GC, ни ворования фокуса.

## Целевые бюджеты (Budgets)

Для сравнения: Electron-оверлеи (Exiled Exchange 2 / PoE Overlay) обычно занимают **200–450+ MB RAM** и постоянно крутят Chromium + Node.js.

| Метрика | Цель (Target) | Жёсткий лимит (Ceiling) | Замерено |
| --- | --- | --- | --- |
| Idle RAM (RSS / Working Set) | **≤ 60 MB** | 100 MB | _TBD (Phase 0)_ |
| Peak RAM (с кешем stats/economy) | **≤ 95 MB** | 150 MB | _TBD_ |
| Idle CPU (оверлей скрыт / PoE2 не в фокусе) | **< 0.2%** | 0.5% | _TBD_ |
| Active CPU (статичная карточка видна) | **< 1.0%** | 2.0% | _TBD_ |
| Active CPU (анимация открытия/закрытия) | **< 3–4%** | 6% | _TBD_ |
| Cold start до готовности хоткеев | **< 300 ms** | 700 ms | _TBD_ |
| Local parse + cache price-check latency | **< 15 ms** | 30 ms | _TBD_ |
| Clipboard-to-popup (до первого кадра карточки) | **< 50 ms** | 100 ms | _TBD_ |
| Бинарник (release, stripped) | **≤ 25 MB** (≤ 30 MB w/ selfupdate) | 40 MB | **`poe2overlay.exe`: 28.63 MB** (22.14 MB без `go-selfupdate`), `poe2probe.exe`: 6.97 MB (`CGO_ENABLED=0`) |
| GC pause (p99) | **< 0.5 ms** | 2 ms | _TBD_ |

## Архитектурные приёмы нулевого накладного расхода

### 1. Zero-Idle Rendering (главный фактор FPS!)
- Когда ни один виджет не виден ИЛИ PoE2 не является активным окном:
  - Окно оверлея **скрывается (`SW_HIDE`)** или цикл рендеринга засыпает на блокирующем канале событий.
  - Никакого постоянного `60 FPS` пустого clear-buffer поверх игры! (Постоянная перерисовка полноэкранного прозрачного окна нагружает Windows DWM compositor и бьёт по 1% low FPS и latency в игре!)
- Когда виден компактный HUD (например, маленький bar):
  - **Dirty-flag rendering**: перерисовка только когда изменились данные, наведение курсора или идёт анимация (~200 ms fade/slide).
  - Размер `HWND` — **не полноэкранный** для локальных виджетов! (Если рисуется карточка 420×560 px — лучше позиционировать компактное окно или держать полноэкранный слой скрытым, пока не нужен).

### 2. Lock-Free чтение экономики и статов
- Вместо `sync.RWMutex` на горячем пути — `atomic.Pointer[EconomySnapshot]` и `atomic.Pointer[StatIndex]`.
- Обновление происходит редко (раз в 10–60 минут): строится новый immutable snapshot в фоне → один атомарный swap.

### 3. Предаллокация и минимум аллокаций в парсере
- Компиляция всех `regexp` строго один раз (`var ... = regexp.MustCompile(...)`), а для частых префиксов/секций — `strings.Cut`, `strings.CutPrefix`, `strings.SplitSeq` (Go 1.24+) вместо тяжёлых regex!
- Парсер `Client.txt` читает чанками через переиспользуемый `bufio.Reader` / `[]byte` буфер; отбрасывает нерелевантные строки (`strings.Contains`) *до* любого regex.

### 4. Кеширование и подавление лишнего I/O
- `golang.org/x/sync/singleflight` на загрузке `data/stats`, `data/items`, `poe.ninja`, `poe2scout`.
- SQLite в режиме `WAL`, `synchronous=NORMAL`, `busy_timeout=5000`, `cache_size=-8000` (8 MB max), prepared statements, batch transactions.
- **ETag / `If-Modified-Since`** для `poe.ninja` и статических JSON от `trade2/data/*`.

### 5. Настройка Go Runtime для desktop-оверлея
- `GOMEMLIMIT` по умолчанию разумный (например, мягкий лимит ~128 MiB через `debug.SetMemoryLimit` — аккуратно протестировать, чтобы не завышать GC CPU).
- `runtime.LockOSThread()` строго на потоке создания окна / Win32 message pump.
- Локальный `pprof` включать **только** под dev-флагом `--pprof=127.0.0.1:6060` (никогда в релизе по умолчанию!).

### 6. Инструменты замеров (когда появится код)
- `go test -bench=. -benchmem ./internal/poe2/parser/...`
- `go tool pprof` (heap + allocs + cpu) во время 10-минутной игровой сессии.
- Windows `PresentMon` / CapFrameX: A/B сравнение PoE2 **без оверлея vs с оверлеем** (средний FPS, 1% low, 0.1% low, frame time variance).
