# Overlay Rendering Stack & Win32 Integration

Главная техническая развилка проекта: как рисовать **по-настоящему красивые** (glassmorphism, свечения, плавные анимации, идеальная типографика RU/EN) и при этом **лёгкие, не ломающие FPS и фокус** прозрачные оверлеи поверх PoE2 на Windows 10/11.

## Сравнение вариантов (Go, 2025/2026)

| Критерий | **Ebitengine v2** | **Gio UI** | **Win32 + Direct2D** | **AllenDang/giu** (ImGui) | **Wails v3 / WebView2** |
| --- | --- | --- | --- | --- | --- |
| Внешний вид (красота/HUD) | ⭐⭐⭐⭐⭐ (GPU шейдеры, glow, плавные анимации, кастомные шрифты) | ⭐⭐⭐⭐ (чистые векторные UI, анимации) | ⭐⭐⭐⭐⭐ (идеальные шрифты ClearType/DirectWrite, native blur/acrylic) | ⭐⭐⭐ (утилитарный вид, сложно сделать «люкс») | ⭐⭐⭐⭐⭐ (HTML/CSS/Tailwind/GSAP — максимум скорости вёрстки) |
| Прозрачность окна | ✅ `ScreenTransparent: true` | ✅ Через GPU контекст + Win32 | ✅ Нативно (`DwmExtendFrameIntoClientArea` / `DirectComposition`) | ⚠️ Нужно хачить GLFW + alpha | ⚠️ Баги в Windows при сочетании с click-through (`#5812`/`#6088`) |
| Click-through | ✅ Встроен `SetWindowMousePassthrough(true)` | ⚠️ Ручной `SetWindowLongPtrW` (`WS_EX_TRANSPARENT`) | ✅ Нативно (`WS_EX_LAYERED \| WS_EX_TRANSPARENT`) | ⚠️ Глобально ломает клики по UI | ❌ Конфликты `IgnoreMouseEvents` с WebView2 child HWND |
| `WS_EX_NOACTIVATE` | Ручной Win32 патч на `HWND` | Ручной Win32 патч на `HWND` | Нативно с момента создания окна | Ручной Win32 патч | Ручной + хрупко из-за `Chrome_WidgetWin` |
| Idle CPU / GPU | ⚠️ По умолчанию 60 TPS → **нужен sleep/hide при простое** | ✅ **Истинно event-driven (0% в простое!)** | ✅ **Истинно event-driven (0% в простое!)** | ⚠️ Обычно непрерывный цикл | ❌ Фоновые процессы Chromium |
| RAM (типично) | ~30–60 MB | ~20–45 MB | **~10–25 MB** | ~25–50 MB | **~150–400+ MB** |
| `CGO_ENABLED=0` | ✅ (purego на Windows) | ✅ (чистый Go / angle) | ✅ (`golang.org/x/sys/windows`) | ❌ (CGO + C++ ImGui) | ✅/⚠️ (зависит от Edge WebView2 runtime) |
| Скорость разработки UI | Средняя (нужно собрать mini design system) | Средняя-высокая (immediate mode) | Низкая (очень много boilerplate) | Высокая | Очень высокая |

## Стратегия выбора

1. **Ядро не зависит от рендерера:** весь UI общается через интерфейс `domain.OverlayHost` (команды `ShowPriceCard`, `UpdateTradeFeed`, `SetMode`, `HideAll`).
2. **Два финалиста для Phase 0 PoC Spike:**
   - **Кандидат A (основной): Ebitengine v2** — максимальная выразительность (Kage шейдеры для мягкого blur/glow/glass-карточек, 60–144 FPS анимации открытия, встроенный `SetWindowMousePassthrough`) при адекватной памяти (~30–60 MB). **Обязательная мера:** скрывать/усыплять окно, когда оверлей не активен, чтобы DWM не тратил ресурсы в игре.
   - **Кандидат B (резервный / ultra-light): Gio UI** — истинно event-driven (0% CPU/GPU в простое), строгая композиция виджетов, меньше размер.
3. **Wails v3 / WebView2** — **НЕ** использовать для прозрачного игрового оверлея поверх PoE2. Можно рассмотреть позже только как *отдельное* окно «Настройки / Аналитика рынка / Конструктор Live Search», если понадобится сложный дашборд.

> Детали решения и критерии выхода из PoC — в [ADR-0001](../decisions/0001-rendering-engine.md).

## Критические нюансы Windows (Win32 Checklist)

### 1. Обязательные Extended Window Styles
```text
WS_EX_TOPMOST     (0x00000008) — поверх окна PoE2
WS_EX_TOOLWINDOW  (0x00000080) — не засоряет Alt+Tab и taskbar
WS_EX_NOACTIVATE  (0x08000000) — НЕ крадёт фокус у игры при показе/клике (когда не нужен ввод текста!)
WS_EX_LAYERED     (0x00080000) — поддержка прозрачности/композитинга
WS_EX_TRANSPARENT (0x00000020) — click-through (включается/выключается динамически по состоянию)
```
> **Важно про ввод текста:** если пользователь открывает интерактивное поле поиска/фильтра в оверлее, `WS_EX_NOACTIVATE` временно снимается (или фокус отдаётся явно), а при закрытии/Esc — **гарантированно возвращается** `HWND` окна PoE2 (`SetForegroundWindow`).

### 2. Режим экрана PoE2
- Без запрещённого DirectX hooking прозрачный `HWND` рисуется поверх игры **только** в режимах:
  - **Windowed Fullscreen (Borderless)** ✅ (рекомендуемый)
  - **Windowed** ✅
- В **Exclusive Fullscreen** Windows DWM обходит обычные topmost-окна → оверлей не будет виден.
- **Решение:** `winhost` детектит стиль окна PoE2; при обнаружении Exclusive Fullscreen показывает ненавязчивое системное уведомление (tray toast) с подсказкой переключиться в Windowed Fullscreen.

### 3. Per-Monitor DPI Awareness (v2)
- Включите `PerMonitorV2` через Windows manifest / `SetProcessDpiAwarenessContext`, иначе на 125% / 150% / 200% масштабировании (особенно при двух мониторах с разным DPI) шрифты будут мыльными, а координаты курсора — смещёнными!

### 4. Позиционирование и multi-monitor
- Снимайте `GetWindowRect` / `GetClientRect` + `ClientToScreen` окна PoE2.
- Все карточки зажимайте (clamp) внутри рабочего прямоугольника того монитора, где находится игра/курсор, чтобы карточка цены не улетала за край экрана.

### 5. Найденные реальные Win32 / GLFW грабли (v0.0.2–v0.0.3)
- **Deadlock `SetWindowPos` в `Update()`:** синхронный `SetWindowPos(..., SWP_FRAMECHANGED)` внутри цикла Ebitengine вешает GLFW на 1-м кадре. Используем горутину + `SWP_ASYNCWINDOWPOS` + `ShowWindowAsync`.
- **Чёрный экран при клике/драге (`GLFW SetWindowMousePassthrough`):** в `ebiten v2.10.7` (`win32_window_windows.go`) вызов `SetWindowMousePassthrough(false)` снимает `WS_EX_LAYERED` если не выставлен `LWA_ALPHA` — прозрачный OpenGL буфер становится сплошным чёрным. **Фикс:** `win32.SetClickThrough` меняет **только** `WS_EX_TRANSPARENT`, всегда сохраняя `WS_EX_LAYERED | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE`.
- **Пропадающий taskbar на Alt+Tab:** окно точного размера монитора (`2560x1080`) с `WS_EX_TOPMOST` триггерит полноэкранный режим DWM. **Фикс:** размер `screenW x (screenH - 1)` + сброс `HWND_TOPMOST` и `SW_HIDE` при потере фокуса PoE2 + PID-scoped `FindOverlayHWND` + single-instance mutex.

### 6. Эстетика (Codex / ChatGPT Dark-Gray UI + Темы)
- **Тема по умолчанию `codex`:** матовый графит `#171717` / `#1f1f1f` / `#2f2f2f`, чёткие 1px рамки `#3a3a3a`, мягкий белый текст `#ececec` / muted `#a1a1aa`, изумрудный акцент `#10a37f` (настраивается).
- **Дополнительные пресеты:** `slate` (холодный графит `#14161b` / `#38bdf8`) и `obsidian` (классическое золото `#100f0e` / `#deb66c`).
- **Настройки в реальном времени:** 6 акцентов, `FontScale` (85–140%), `UIScale` (85–135%), `Opacity` (55–100%), сохраняются в `%APPDATA%\poe2-luxury-helper\config.toml`.
