# Design

## Context

- Таблица `accounts` (L1.3) уже содержит `role`, `permissions text[]`, `disabled`, `revision`. Матрица прав и `RequireSession` — L1.6/L1.5.
- Предпосылки: архивированы L1.1–L1.6. Перед apply сверить с кодом (`/opsx:update`).

## Goals / Non-Goals

**Goals:** CRUD учёток и групп, полномочия как часть матрицы, инвариант local-admin.

**Non-Goals:** LDAP (L2.2–L2.3), назначение групп отчётам (L6.3), отзыв ссылок (реализует L7.7 через интерфейс отсюда).

## Decisions

### D1. Схема групп
`access_groups(id uuid, name text, name_norm text unique, revision, created_at)`, `account_groups(account_id, group_id)` с каскадом. Связь отчёт–группа добавит L4.1. `name_norm` — `lower(name)` (Unicode case-fold через Go при записи).

### D2. Полномочия в матрице
`auth.Perm` получает флаг требуемого полномочия; эффективные полномочия: admin — оба, editor — из `accounts.permissions`, viewer — пусто. Для ldap-учётки при роли не editor вычисленные полномочия игнорируются (L2.3 пишет их, проверка — здесь).

### D3. Инвариант local-admin
Изменение роли, `disabled` или удаление admin выполняется в транзакции с `SELECT id FROM accounts WHERE source='local' AND role='admin' AND NOT disabled FOR UPDATE`; если после изменения их ноль — 409. Блокировка всех строк local-admin сериализует конкурентные понижения (A06).

### D4. Хуки отзыва
Пакет `internal/auth` объявляет `Revoker` с методами `RevokeAccountCredentials(ctx, q, accountID)` (сессии, токены, коды) и `RevokePublicLinks(ctx, q, accountID)`. Ссылки и коды привязки появятся позже (L7.7, L3.1); до этого реализации — no-op. Это позволяет L2.1 вызывать отзыв в нужных местах уже сейчас.

### D5. Удаление учётки
`DELETE` удаляет строку `accounts` (каскад на сессии, токены, группы). Журнал и аудит хранят логин текстом (audit-log), внешнего ключа нет. Tombstone ldap-учётки — L2.2.

## Risks / Trade-offs

- [`FOR UPDATE` по всем local-admin] → их единицы, блокировка дешёвая.
