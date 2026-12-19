# Overlay UX Modules & Hotkey State Machine

Оверлей строится как набор **независимых компактных модулей**, которые можно включать/выключать по отдельности. По умолчанию на экране — **чистота** (никакого визуального шума во время боя).

## Машина состояний (Focus & Input FSM)

```mermaid
stateDiagram-v2
    [*] --> Hidden
    Hidden --> PassiveHUD: PoE2 foreground & HUD enabled
    PassiveHUD --> Hidden: PoE2 unfocused / minimized / panic hotkey
    PassiveHUD --> PriceCard: Price Check hotkey (e.g. Ctrl+D)
    Hidden --> PriceCard: Price Check hotkey (while PoE2 active)
    PriceCard --> PriceCardInteractive: Click card / pin / toggle filter
    PriceCardInteractive --> PassiveHUD: Esc / close / click outside
    PriceCard --> PassiveHUD: Esc / mouse leaves (if unpinned)
    PassiveHUD --> CommandPalette: Toggle hotkey (e.g. Shift+Space)
    CommandPalette --> PassiveHUD: Esc / execute
```

| Состояние | `WS_EX_TRANSPARENT` | `WS_EX_NOACTIVATE` | Рендер |
| --- | --- | --- | --- |
| `Hidden` | ON | ON | **Спящий / `SW_HIDE`** (0% GPU/CPU) |
| `PassiveHUD` | ON (click-through!) | ON | Dirty-only (обновление раз в 0.5–1s или по событию) |
| `PriceCard` (peek) | OFF на зоне карточки / ON снаружи | ON (не ворует фокус!) | Активный при анимации, затем static |
| `PriceCardInteractive` / `CommandPalette` | OFF | OFF (только когда нужен ввод!) | Активный; на выходе фокус возвращается PoE2 |

## Модули (приоритет реализации)

### P0 — MVP (первый рабочий вертикальный срез)
1. **Price Check Card (`Ctrl+D`):**
   - Мгновенный вывод оценки для Unique / Currency / Fragment / Uncut Gem / Waystone из локального кеша (`poe.ninja` / `poe2scout`).
   - Для Rare / Magic / сложных предметов: отображает распарсенные моды (с тиром T1–Tn, префикс/суффикс, перцентилем ролла), позволяет **галочками** выбрать нужные статы и сделать live-запрос к `api/trade2`.
   - Показывает распределение цен (min / p25 / median / p75 в `div` / `ex` / `chaos`), пометку **`securable` (merchant buyout)** vs обычный онлайн-трейд, возраст листинга.
2. **Compact Economy Bar (опционально, скрываем хоткеем):**
   - Мини-строка с курсом `Divine ↔ Exalted ↔ Chaos` + % изменения за 24ч из кеша.

### P1 — Ежедневный комфорт
3. **Trade Whisper Panel (на базе `Client.txt`):**
   - Красивые мини-карточки входящих торговых запросов (имя, предмет, цена, лига).
   - Кнопки **строго 1 клик = 1 действие** (скопировать команду в буфер или одна отправка, на усмотрение пользователя и в рамках ToS — см. [tos-compliance.md](../poe2/tos-compliance.md)).
   - Поддержка очистки/игнора и истории последних сделок.
4. **Live Search Toast Feed:**
   - Встроенный клиент `wss://.../api/trade2/live/poe2/...` без необходимости держать 15 вкладок браузера.
   - Умная звуковая/визуальная нотификация, дедупликация, кнопка «Открыть на trade2 / скопировать».
5. **Zone & Map Session Tracker (на базе `Client.txt`):**
   - Таймер текущей карты, количество порталов/заходов, история зон за сессию, простой трекер времени (всё чисто локально и read-only).

### P2 — «Luxury»-фичи и эндгейм-удобства
6. **Item Mod & Craft Helper (на базе `Ctrl+Alt+C`):**
   - Подсветка открытых префиксов/суффиксов (например `2P / 3S — открыт 1 префикс`), качество ролла внутри тира (визуальная полоска 0–100%), быстрый линк на `poe2db`.
   - Поддержка специфики PoE2: Runes, Soul Cores, Desecrated/Corrupted, Spirit, Waystone tier/delirium.
7. **Collapsible Cheat Sheets:**
   - Карманные карточки (на хоткей, полупрозрачные): таблица резистов/штрафов, боссы/акты, рецеты/орбы/обмены, регулярки для поиска по сундуку (stash regex builder — копирует regex в буфер!).
8. **Command Palette / Quick Settings (`Shift+Space`):**
   - Быстрый поиск по предметам/ценам, переключение лиги, пауза оверлея, редактор позиций виджетов (drag-mode).

## Обязательные UX-принципы (обновлено v0.0.3)
- **Хоткеи ТОЛЬКО в PoE2:** `hotkey.Manager` регистрирует глобальные клавиши исключительно пока окно `Path of Exile 2` активно (foreground), и мгновенно снимает их при Alt+Tab / на рабочем столе + debounce 350 ms от автоповтора.
- **WASD-безопасный пресет по умолчанию (`wasd`):** `Ctrl+E` (Price Check), `Ctrl+Alt+E` (Pinned), `Alt+Q` (Wiki), `Shift+Space` (Menu), `F5` (Hideout), `F9` (Char Select), `Ctrl+Alt+H` (Panic Hide). Переключается на `classic` (`Ctrl+D`) в Settings. `SendSingleCopyShortcut` не отпускает физически зажатые `Ctrl`/`Alt` и ждёт отпускания `W`/`A`/`S`/`D`, используя `MapVirtualKeyW` scan codes.
- **Чистый старт:** при запуске видна только компактная полоска курса (`Economy Bar`), всё остальное выключено до вызова.
- **Устойчивость к alt-tab и taskbar:** окно `screenW x (screenH - 1)` скрывается и снимает `HWND_TOPMOST` при потере фокуса PoE2 (исключение — явный клик по иконке в системном трее).
