# Design

## Context

- Бот (`internal/tg_bot`, telego): `router.go` регистрирует команды и колбэки, `middlewares/mw.go` фильтрует по таблице `users` бота. Здесь бот ещё работает по старой таблице; переход на учётки — L3.2. `/link` регистрируется без фильтра пользователя.
- Интерфейс `Revoker` (L2.1) и смена пароля (L1.6) уже вызывают отзыв кодов как no-op — здесь появляется реализация.
- Предпосылки: архивированы ЛК-1, ЛК-2. Перед apply сверить с кодом (`/opsx:update`).

## Goals / Non-Goals

**Goals:** код, `/link`, отвязка.

**Non-Goals:** права бота по роли (L3.2), отмена личных доставок (подключится в L7.1 через тот же метод отвязки).

## Decisions

### D1. Хранение
`accounts.telegram_id bigint unique null`. `telegram_link_codes(account_id pk fk cascade, code_hash bytea unique, expires_at, created_at)` — PK по учётке даёт «не больше одного кода» (новый код — upsert). Счётчик выдач за час — таблица `telegram_link_issues(account_id, issued_at)` с очисткой старше часа; хранить в памяти нельзя: выдача — операция ЛК, её лимит должен пережить рестарт.

### D2. Атомарное применение
Одна транзакция: `DELETE FROM telegram_link_codes WHERE code_hash=$1 AND expires_at>now() RETURNING account_id` → проверка, что Telegram ID свободен и у учётки нет привязки → `UPDATE accounts SET telegram_id`. `DELETE ... RETURNING` гарантирует однократное потребление при гонке; уникальный индекс `telegram_id` — защиту от двух учёток.

### D3. Лимит попыток в боте
Скользящее окно в памяти по Telegram ID (как rate-limit входа, L1.3): одинаковое сообщение и при превышении.

## Risks / Trade-offs

- [Ошибка уникальности при гонке двух разных кодов на один Telegram ID] → транзакция откатывается, пользователь видит `telegram_already_linked`.
