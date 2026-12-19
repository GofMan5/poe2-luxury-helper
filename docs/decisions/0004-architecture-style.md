# ADR-0004: Modular Monolith (Ports & Adapters) + Manual Constructor DI

- **Status:** Accepted
- **Date:** 2026-12-19

## Context

Проект — единое desktop-приложение со сложной комбинацией доменов (парсинг PoE2, нечёткий матчинг модов, сетевые клиенты, rate limiter, SQLite, Win32, графический оверлей). Необходимо сохранить высокую скорость разработки и тестируемость, не впадая в over-engineering (микросервисы, тяжёлые DI-фреймворки).

## Decision

1. **Modular Monolith + Hexagonal Architecture (Ports & Adapters):**
   - `internal/domain/` — чистые модели и интерфейсы (только stdlib).
   - `internal/poe2/` — чистая доменная логика (парсер, матчер модов, билдер запросов, оценка цен, парсер `Client.txt`).
   - `internal/adapters/` — изолированные реализации (Win32, overlay renderer, hotkey, clipboard, logtail, trade2, economy, sqlite, secrets, tray).
   - `internal/app/` — единая точка сборки (composition root), typed event bus и управление lifecycle через `context.Context` + `errgroup`.
2. **Manual Constructor DI** (вместо `wire` / `dig` / `fx` / `do`):
   - На масштабе 10–15 компонентов явные конструкторы в `internal/app/app.go` проще читать, отлаживать и рефакторить, без кодогенерации и reflection.

## Consequences

- **Плюсы:** нулевая магия, простая замена рендерера/API/БД, молниеносные unit-тесты ядра без Windows/GPU/сети.
- **Минусы:** чуть больше явного wiring-кода в `app.go` (полностью окупается прозрачностью).
