# Design

## Context

- Проверка учётных данных и `auth.ClientIP` — из L1.3; аудит и `audit.Actor` — из L1.2.
- Предпосылки: архивированы L1.1–L1.3. Перед apply сверить с кодом (`/opsx:update`).

## Goals / Non-Goals

**Goals:** аутентификация запросов ЛК по cookie, CSRF, профиль.

**Non-Goals:** API-токены (L1.5), матрица прав (L1.6), ограничения при `must_change_password` (L1.6).

## Decisions

### D1. Таблица `sessions`
`id uuid pk, account_id uuid fk on delete cascade, token_hash bytea unique (sha256 от 256-битного ID), csrf_token text, created_at, last_request_at, ip inet, user_agent text`. SHA-256 без соли достаточен: ID случайный 256 бит, перебор невозможен; argon2 здесь лишний на каждый запрос.

### D2. Middleware аутентификации
`auth.Authenticate` на группах auth/lk: ищет сессию по хешу cookie, проверяет сроки на управляемых часах, обновляет `last_request_at` не чаще раза в минуту (снижает запись в БД; на точность 8-часового простоя не влияет), кладёт учётку и `audit.Actor` в контекст. Проверка состояния учётки (disabled) — на каждом запросе по той же выборке (join с `accounts`).

### D3. CSRF и Origin
`auth.CSRF` для изменяющих методов при аутентификации cookie: `subtle.ConstantTimeCompare` заголовка с `csrf_token`; `Origin`, если есть, равен `lk.public_origin`. Для `login` — только проверка `Origin`.

### D4. Лимит 20 сессий
В транзакции входа: `SELECT ... FOR UPDATE` сессий учётки, при 20 — удаление самой давней по `last_request_at, created_at, id`, затем вставка. Блокировка строк учётки сериализует параллельные входы.

### D5. Уточнения при реализации
- Миграция `014_sessions.sql`; id сессии генерирует приложение (postgres 9.6). Истёкшие сессии учётки удаляются в транзакции входа до подсчёта лимита: лимит считается по действующим.
- Cookie `sbot_session`. Успешный вход отвечает 200 с тем же телом, что `auth/me` (в нём CSRF-токен); 204 из L1.3 заменяется.
- Создание сессии — отдельная транзакция после успешной проверки пароля: `SELECT ... FOR UPDATE` строки учётки сериализует входы, затем удаление сессии из присланной cookie той же учётки, удаление истёкших, вытеснение самой давней при 20, вставка.
- Ошибки: нет/истёкшая/неизвестная сессия — 401 `unauthorized`; CSRF или Origin — 403 `csrf_failed` (один код для обоих); Bearer на `login` — 400 `unsupported_auth_method`; чужая или неизвестная сессия в `DELETE sessions/{id}` — 404.
- `auth/me`: `{id, login, display_name, email, source, role, permissions, groups, telegram_linked, csrf_token, must_change_password}`; `permissions` у admin — оба, у viewer — пусто, у editor — из учётки. `groups` пока `[]` (L2.1), `telegram_linked` пока `false` (L3.1).
- `GET sessions` — `{items:[{id, created_at, last_request_at, ip, user_agent, current}], total}`; User-Agent обрезается до 512 байт.
- Аудит: `auth.logout`, `session.delete`, `session.evict` (вытеснение при 21-м входе).

## Risks / Trade-offs

- [Обновление `last_request_at` раз в минуту] → простой считается с точностью до минуты; граничный тест A02 пишется с учётом этого правила (порог проверки — по сохранённому значению).
