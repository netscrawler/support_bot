# Proposal

## Why

После проверки пароля браузеру нужна серверная сессия, защищённая от кражи, фиксации и подделки запросов, а клиенту — способ узнать, кто он и что ему доступно. Этап ЛК-1, изменение L1.4.

## What Changes

- Успешный `POST /api/v1/auth/login` создаёт серверную сессию: cookie с 256-битным ID (`HttpOnly`, `Secure`, `SameSite=Lax`, `Path=/`, без `Domain`), в БД только хеш ID; ID всегда новый (LK-SES-01, LK-SES-05).
- Срок: 8 часов без запросов или 7 дней от входа (LK-SES-02).
- CSRF: каждый изменяющий запрос с cookie требует `X-CSRF-Token` и совпадения `Origin` с `lk.public_origin`, если `Origin` есть. Вход CSRF не требует, пришедшая cookie игнорируется, а её действующая сессия той же учётки удаляется (LK-SES-03, LK-AUTH-04).
- `POST /api/v1/auth/logout`, `GET /api/v1/auth/sessions`, `DELETE /api/v1/auth/sessions/{id}`: выход, свои сессии (время входа, последний запрос, IP, User-Agent) и завершение любой из них (LK-SES-04).
- Не больше 20 сессий на учётку: вход при 20 вытесняет сессию с самым давним последним запросом, это пишется в аудит (LK-AUTH-06).
- `GET /api/v1/auth/me`: учётка, роль, действующие полномочия, группы, признак привязки Telegram, CSRF-токен, флаг обязательной смены пароля (LK-USR-06).
- `Secure` отключается только настройкой `lk.cookie_secure=false` для разработки (LK-SES-06).

Требования: LK-SES-01..06, LK-AUTH-04, LK-USR-06. Приёмка: A02.

## Capabilities

### New Capabilities
- `lk-sessions`: браузерные сессии ЛК, cookie, CSRF и Origin, выход, список своих сессий, лимит сессий и профиль `auth/me`.

### Modified Capabilities

## Impact

- БД: миграция `sessions` (следующий `NNN`, `sqlc.yaml`).
- Код: `internal/auth` (сессии, middleware аутентификации и CSRF), маршруты auth в OpenAPI и `internal/api/http`.
- Предпосылки: L1.1–L1.3 в архиве.
