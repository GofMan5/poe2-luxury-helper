# ADR-0001: Overlay Rendering Engine (Ebitengine / Gio vs WebView2)

- **Status:** Proposed (pending Phase 0 PoC benchmark)
- **Date:** 2026-12-19

## Context

Требования к игровому оверлею поверх Path of Exile 2 (Windows 10/11):
- Премиальный внешний вид (glassmorphism, мягкие свечения, плавные 120–160 ms анимации, чёткие шрифты RU/EN с `tabular-nums`).
- Почти нулевое влияние на игру: < 80 MB RAM, < 0.5% CPU в простое, 0 просадок 1% low FPS.
- Надёжная работа `WS_EX_TOPMOST`, `WS_EX_LAYERED`, `WS_EX_TRANSPARENT` (click-through) и `WS_EX_NOACTIVATE` (не крадёт фокус).

## Decision

1. Абстрагировать рендеринг за интерфейсом `domain.OverlayHost` (полная изоляция от ядра).
2. **Не** использовать Electron и **не** использовать Wails v3 / WebView2 для прозрачного игрового слоя (высокий RAM ~150–400 MB + подтверждённые Windows-конфликты per-pixel CSS прозрачности и `IgnoreMouseEvents` click-through).
3. Провести короткий **Phase 0 PoC Spike** между двумя pure-Go кандидатами:
   - **Primary: `Ebitengine v2`** (`ScreenTransparent` + `SetWindowMousePassthrough` + Kage shaders + adaptive hide/sleep).
   - **Challenger: `Gio UI`** (истинно event-driven 0% idle GPU/CPU + ручной Win32 `HWND` стиль).

## Exit Criteria для выбора победителя в PoC

Оба прототипа должны показать одну и ту же карточку Price Check поверх PoE2 Borderless Windowed на 100% и 150% DPI:
- Idle RAM ≤ 65 MB
- Idle CPU ≤ 0.3% (когда карточка скрыта)
- Click-through работает без миганий и не крадёт фокус у PoE2
- Кириллица + латиница + цифры идеально резкие
- Суммарный объём кода карточки и удобство поддержки адекватны

## Consequences

- **Плюсы:** компактный один бинарник (~15–25 MB), в 4–6× меньше RAM чем Electron/WebView2, нет браузерного движка в памяти, полный контроль над Win32 `HWND`.
- **Минусы:** требуется создать свой небольшой набор UI-примитивов (card, chip, Sparkline, scroll list, tooltip) в `internal/adapters/overlay/widgets/`.
- **Компромисс:** для тяжёлых экранов настроек/аналитики (если понадобятся позже) допустимо добавить отдельное окно на Wails/WebView2, которое запускается только по запросу и полностью выгружается при закрытии.
