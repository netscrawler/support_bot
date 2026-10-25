# Proposal

## Why

У ЛК пока нет HTTP API: есть только публичный маршрут `/api/v1/public/report/{id}` со своим форматом ошибок `{code,message}`. Все этапы ЛК (вход, отчёты, запуски) должны говорить на одном контракте: одинаковые ошибки, пагинация, request_id, лимиты и описание в OpenAPI. Если заложить это сразу, его не придётся переделывать в каждом маршруте. Этап ЛК-1 плана `docs/plan.md`, изменение L1.1.

## What Changes

- Префиксы `/api/v1/auth/...` и `/api/v1/lk/...` и флаг `lk.enabled` (по умолчанию `false`): при выключенном флаге маршруты auth/lk отвечают 404, публичный API, cron и бот работают как раньше (LK-OPS-07).
- Единый формат ошибки `{code,message,error,request_id,fields?}` для auth, lk и публичного API. **BREAKING** для публичного API: добавляются обязательные поля `error` и `request_id` (LK-API-02, LK-API-08).
- Серверный request_id в каждом ответе (`X-Request-ID`) и в логах; входное значение принимается только после проверки формата (LK-API-11).
- Строгий JSON: Content-Type, дубли ключей, неизвестные поля, лимит тела — 400/413/415 (LK-API-05, LK-API-08).
- Пагинация `limit`/`offset` → `{items,total}`, правила сортировки и фильтров (LK-API-03, LK-API-09).
- `Cache-Control: no-store` на ответах auth/lk (LK-LIFE-17).
- `docs/lk/openapi.yaml` (OpenAPI 3.1) отдаётся по `GET /api/v1/openapi.yaml` без авторизации; контрактный тест сверяет зарегистрированные бизнес-маршруты с OpenAPI в обе стороны (LK-API-04, LK-API-12).
- Новые настройки `lk.*` (`enabled`, `public_origin`, `trusted_proxies`, `cookie_secure`) в `config.example.yaml` и проверка конфига: включённый ЛК требует `public_origin` (LK-OPS-03). Требование «наружу только за HTTPS-прокси» записано в `config.example.yaml` (LK-NFR-01).

Требования: LK-API-01..05, LK-API-08..13, LK-NFR-01..04, LK-OPS-03, LK-OPS-07. Приёмка: A15 в части лимитов тела, JSON и пагинации; полностью A15 закрывается в L9.4.

## Capabilities

### New Capabilities
- `lk-api`: общий контракт HTTP API ЛК: префиксы, формат ошибок, request_id, строгий JSON, пагинация, OpenAPI, флаг `lk.enabled`.

### Modified Capabilities
- `config-validation`: добавляются правила секции `lk` (включённый ЛК требует `public_origin`, `trusted_proxies` — список CIDR).

## Impact

- Код: `internal/pkg/httplib` (ошибки, декодер, пагинация), `internal/api/http` (группы маршрутов, middleware request_id и no-store), `internal/config/config.go`, `internal/app/module_http.go`, обработчик публичного отчёта (новый формат ошибки).
- Новые файлы: `docs/lk/openapi.yaml`, контрактный тест маршрутов.
- Конфиг: секция `lk` в `config/config.example.yaml`.
- БД: без изменений.
- Публичный API меняет тело ошибки (добавляются поля), коды ответов не меняются.
