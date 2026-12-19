# ADR-0003: Header-Driven Adaptive Rate Limiter & Multi-Source Economy

- **Status:** Accepted
- **Date:** 2026-12-19

## Context

- Официальный `api/trade2` возвращает динамические лимиты в заголовках (`X-Rate-Limit-Policy`, `X-Rate-Limit-Rules`, `X-Rate-Limit-*`, `Retry-After`).
- IP-лимит **общий** с браузером пользователя: агрессивный запрос из оверлея ломает и `pathofexile.com/trade2` в браузере.
- Большинство проверок (валюта, уники, руны, фрагменты, камни) не требуют live-запроса к GGG и могут обслуживаться из локального кеша `poe.ninja` / `poe2scout`.

## Decision

1. **Двухскоростной пайплайн оценки цен:**
   - Fast Path (< 15 ms): локальный immutable `EconomySnapshot` из `poe.ninja` (ETag, ~30–60 мин) + `poe2scout` (резерв, ~15 мин), персистентный в SQLite.
   - Deep Path (по запросу / для rare): `api/trade2` с чанками ≤ 10 ID на `/fetch/`.
2. **Адаптивный rate limiter по каждой policy:**
   - Парсит все окна `max:interval:penalty` и `state` из ответа.
   - Держит резервный слот (safety margin) в коротких окнах, чтобы не блокировать браузер пользователя.
   - Реализует приоритетную очередь (`Interactive` > `LiveSearch` > `Prefetch`).
   - Тестируется детерминированно через Go 1.25 `testing/synctest`.

## Consequences

- **Плюсы:** нулевой риск случайного `429`-шторма, мгновенный UI на популярных предметах, устойчивость к падению одного из комьюнити-API.
- **Минусы:** требуется аккуратно маппить названия/ID предметов между `poe.ninja`, `poe2scout` и `trade2/data/items` (завести единый нормализатор ключей в `internal/poe2/`).
