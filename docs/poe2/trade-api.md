# Official PoE2 API & `api/trade2` Reference

> **Статус:** проверено по открытым источникам и dev-документации GGG на `2026-12-19`.
> Так как `api/trade2` — внутренний веб-API сайта (без отдельного гарантированного SLA), все схемы должны быть устойчивы к появлению новых полей и регулярно проверяться `cmd/poe2probe`.

## 1. Официальный Developer API (OAuth 2.1)

- Эндпоинты авторизации: `/oauth/authorize`, `/oauth/token` (OAuth 2.1).
- Типы клиентов:
  - **Confidential Client** (серверный backend с секретом): access token — **28 дней**, refresh token — **90 дней**.
  - **Public Client** (десктоп-приложения через PKCE): предпочтительный путь для публичного релиза, без хранения client secret на ПК пользователя.
- Параметр realm для PoE2 на поддерживаемых эндпоинтах: **`realm=poe2`** (наряду с `pc`, `xbox`, `sony`).
- Обязательный `User-Agent`:
  ```http
  User-Agent: OAuth {clientId}/{version} (contact: {contact})
  ```
- Основные OAuth Scopes:
  - **Account (`account:*`):** `account:profile`, `account:leagues`, `account:stashes`, `account:characters`, `account:league_accounts`, `account:item_filter`.
  - **Service (`service:*`, только Confidential Client / `client_credentials`):** `service:leagues`, `service:leagues:ladder`, `service:psapi` (Public Stash API), `service:cxapi` (Currency Exchange API).
  - *(Примечание: отдельного `service:stashes` не существует — личные сундуки это `account:stashes`, глобальные публичные — `service:psapi`.)*

## 2. Trade 2 Web API (`www.pathofexile.com/api/trade2/`)

### Статические и справочные эндпоинты (`GET`, кешировать локально!)
| Назначение | Endpoint | Рекомендация по кешу |
| --- | --- | --- |
| Лиги | `/api/trade2/data/leagues` | 1–6 ч |
| Статические категории / иконки | `/api/trade2/data/static` | 24 ч (или по версии/ETag) |
| Фильтры | `/api/trade2/data/filters` | 24 ч |
| Все моды/статы (ID ↔ шаблон) | `/api/trade2/data/stats` | 24 ч (критично для `statmatch`!) |
| Базовые типы и уники | `/api/trade2/data/items` | 24 ч |

### Поиск предметов (`POST`)
```text
POST https://www.pathofexile.com/api/trade2/search/poe2/{league_name}
```
Базовый скелет payload:
```json
{
  "query": {
    "status": {
      "option": "securable"
    },
    "type": "Gold Ring",
    "stats": [
      {
        "type": "and",
        "filters": [
          { "id": "explicit.stat_3299347043", "value": { "min": 25 }, "disabled": false }
        ]
      }
    ],
    "filters": {
      "trade_filters": {
        "filters": {}
      }
    }
  },
  "sort": {
    "price": "asc"
  }
}
```

#### Особенность PoE2: Async Merchant Trade / `status.option`
С введением асинхронной торговли (Merchant Stash Tabs через NPC-прокси, например Ange в убежище) появились важные режимы фильтра `status.option`:
- `securable` / instant buyout — предметы, доступные к асинхронному выкупу (часто лучший индикатор **реальной** цены без AFK/прайсфикса!).
- `available` / `online` / `any` — стандартные варианты (точные доступные значения брать динамически из `/api/trade2/data/filters` при старте, **не хардкодить** слепо!).

### Получение деталей предметов (`GET`)
```text
GET https://www.pathofexile.com/api/trade2/fetch/{id_1},{id_2},...,{id_10}?query={search_id}
```
> **Жёсткое ограничение:** максимум **10 ID** за один запрос! При 11+ сервер вернёт `"Invalid query"`. Всегда резать слайс чанками по 10.

### Live Search (WebSocket)
```text
wss://www.pathofexile.com/api/trade2/live/poe2/{league_name}/{query_id}
```
1. Сначала выполняется `POST /search/poe2/{league}` → получаем `{query_id}`.
2. Подключаемся по WebSocket (библиотека `coder/websocket`) с валидным `User-Agent`, `Origin: https://www.pathofexile.com` и `Cookie: POESESSID=...`.
3. Сервер стримит новые item ID → батчим до 10 шт. с дебаунсом (250–500 ms) → отправляем в `/fetch/` через **общий rate limiter**.

## 3. Аутентификация для `trade2`
- Без авторизации статические эндпоинты работают, но поисковые запросы имеют более жёсткий лимит по IP, а часть функций (вкл. Live WS) может возвращать `403`.
- Передача `Cookie: POESESSID=<value>` даёт стандартный пользовательский tier лимитов.
- **Безопасность:** пользователь вводит `POESESSID` сам (никогда не парсим куки браузера скрытно!). Храним **только** в Windows DPAPI / Credential Manager. Маскируем в логах `slog`.
- **Важно:** `POESESSID` нельзя коммитить, отправлять на сторонние серверы или просить у пользователя в облачный прокси.

## 4. Динамический Rate Limiting (ОБЯЗАТЕЛЬНО!)

GGG отдаёт актуальные правила **в заголовках каждого ответа** (не полагаться на захардкоженные числа!):
```http
X-Rate-Limit-Policy: trade-search-request-limit
X-Rate-Limit-Rules: ip,account
X-Rate-Limit-Ip: 5:10:60,15:60:300,30:300:1800
X-Rate-Limit-Ip-State: 1:10:0,1:60:0,1:300:0
Retry-After: 60
```
Формат каждой записи: **`maxHits : windowSeconds : penaltySeconds`**.
- В одном правиле может быть **несколько** окон (burst 5–10s, medium 60s, sustained 300s+).
- Состояние хранится **отдельно для каждой policy** (`search`, `fetch`, `exchange`, `data`).
- **Общий пул с браузером!** Если оверлей словит `429`, у пользователя одновременно заблокируется и вкладка `pathofexile.com/trade2` в браузере.

### Алгоритм адаптивного лимитера (см. [ADR-0003](../decisions/0003-rate-limit-engine.md))
1. После каждого HTTP-ответа парсить `X-Rate-Limit-Policy`, `X-Rate-Limit-Rules`, `X-Rate-Limit-{Rule}` и `X-Rate-Limit-{Rule}-State`.
2. Оставлять safety margin (например, **1 слот запаса** в коротком окне, чтобы браузер пользователя не задохнулся).
3. На `429` — уважать `Retry-After` + jitter, переводить policy в cooldown, показывать компактный статус в UI (не спамить ретраями!).
4. Приоритет очереди: `Interactive PriceCheck` > `LiveSearch Batch` > `Background Prefetch`.
5. Обязательный честный `User-Agent`:
   - с OAuth: `OAuth {clientId}/{version} (contact: {contact})`
   - без OAuth (личное локальное использование): `POE2LuxuryHelper/{version} (contact: {contact})`
