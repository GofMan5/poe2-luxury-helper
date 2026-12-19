# PoE2 Community Economy & Data APIs

Зачем нужны комьюнити-API поверх `api/trade2`:
1. **Мгновенный (< 15 ms) price check** без удара по жёсткому rate limit GGG.
2. **История цен и спарклайны** (тренды за дни/недели).
3. **Курсы валют** (`Divine ↔ Exalted ↔ Chaos`) для нормализации всех листингов.
4. **Отказоустойчивость:** если один сервис лежит или меняет схему, срабатывает fallback.

## 1. `poe.ninja` (PoE2 Economy API)

- **Статус:** проверено `2026-12-19`. Только economy-эндпоинты (публичного character/profile API нет).
- **Обновление данных:** ~раз в час.
- **Кеш на стороне сервиса:** ~5 минут, **ETag-friendly** → обязательно поддерживать `If-None-Match`!

### Эндпоинты
```text
# Список активных лиг
GET https://poe.ninja/poe2/api/economy/leagues

# Currency Exchange (валюты, руны, soul cores, фрагменты, uncut gems и т.д.)
GET https://poe.ninja/poe2/api/economy/exchange/current/overview?league={league}&type={type}

# Предметы / уники (stash overview)
GET https://poe.ninja/poe2/api/economy/stash/current/item/overview?league={league}&type={type}
```
Известные категории (`type`) для `stash/current/item/overview`:
`UniqueWeapon`, `UniqueArmour`, `UniqueAccessory`, `UniqueFlask`, `UniqueCharms`, `UniqueJewel`, `UniqueRelics`.
*(Точный перечень актуальных `type` для `exchange` и `stash` сверять в `cmd/poe2probe` на текущем патче.)*

### Типичная структура ответа `exchange/current/overview`
```json
{
  "lines": [
    {
      "id": "stable-identifier",
      "primaryValue": 1.25,
      "volumePrimaryValue": 450.0,
      "maxVolumeCurrency": "divine",
      "maxVolumeRate": 0.8,
      "sparkline": { "data": [1.1, 1.2, 1.25], "totalChange": 0.15 }
    }
  ],
  "core": {
    "primary": "chaos",
    "secondary": "exalted",
    "rates": {},
    "items": {
      "stable-identifier": { "name": "Item Name", "icon": "https://web.poecdn.com/..." }
    }
  }
}
```

## 2. `poe2scout` (`api.poe2scout.com`, OpenAPI v1)

- **Документация:** `https://api.poe2scout.com/swagger/index.html`
- **OpenAPI Spec:** `https://api.poe2scout.com/openapi/v1.json`
- **Репозиторий:** `https://github.com/poe2scout/poe2scout`
- **Рекомендуемый интервал опроса:** **10–15 минут** (не спамить!).

### Ключевые эндпоинты
```text
GET /health/ready
GET /health/live

GET /Realms
GET /Realms/{realm}/Filters

GET /{realm}/Leagues
GET /{realm}/Leagues/{leagueName}/ExchangeSnapshot
GET /{realm}/Leagues/{leagueName}/SnapshotHistory
GET /{realm}/Leagues/{leagueName}/SnapshotPairs
GET /{realm}/Leagues/{leagueName}/ReferenceCurrencies

GET /{realm}/Leagues/{leagueName}/Currencies/ByCategory
GET /{realm}/Leagues/{leagueName}/Currencies/{apiId}
GET /{realm}/Leagues/{leagueName}/Currencies/Pairs/{c1}/{c2}/History

GET /{realm}/Leagues/{leagueName}/Items
GET /{realm}/Leagues/{leagueName}/Items/Categories
GET /{realm}/Leagues/{leagueName}/Items/PriceHistory
GET /{realm}/Leagues/{leagueName}/Items/{itemId}
GET /{realm}/Leagues/{leagueName}/Items/{itemId}/History
GET /{realm}/Leagues/{leagueName}/Items/{itemId}/DailyStatsHistory

GET /{realm}/Leagues/{leagueName}/Uniques/ByCategory
```

> **Лайфхак:** в Go можно позже сгенерировать строго типизированного клиента из `openapi/v1.json` через `ogen` или `oapi-codegen` (через `go tool` директиву в `go.mod`), либо написать тонкий ручной клиент только под нужные 4–5 эндпоинтов (меньше зависимостей и быстрее сборка!).

## 3. `poe2db.tw`
- **Роль:** база знаний и датамайн (гемы, базы, префиксы/суффиксы, теги, тиры, веса модов, рецепты, обмен).
- **Использование в приложении:**
  - Deep-link из оверлея (открытие страницы базы/предмета/мода по клику).
  - Не скрейпить агрессивно в рантайме! При необходимости весов/тегов для Craft Helper — использовать периодически обновляемый локальный JSON-дамп или уважительный кеш.

## 4. Стратегия агрегации и Fallback

```text
Price Lookup (Unique / Currency / Stackable)
  1. In-memory atomic.Pointer[EconomySnapshot]  (< 1 ms)
     ├─ Источник 1: poe.ninja (ETag, обновление раз в 30–60 мин)
     └─ Источник 2: poe2scout (резерв + глубокая история/пары, раз в 15 мин)
  2. SQLite last-known-good snapshot (если старт без сети)
  3. On-demand api/trade2 (для редких/нестандартных/рарок или по кнопке "Live Check")
```

## 5. Правила вежливого клиента
- Всегда передавать честный `User-Agent: POE2LuxuryHelper/{version} (contact: {contact})`.
- Никаких параллельных штормов запросов (оборачивать в `singleflight.Group`).
- Хранить `ETag` и `last_fetched_at` в SQLite, чтобы частый перезапуск оверлея не бил по комьюнити-серверам повторно.
- Хранить локальные иконки валют/уников (опциональный LRU-кеш на диске), чтобы не тянуть CDN на каждом открытии карточки.
