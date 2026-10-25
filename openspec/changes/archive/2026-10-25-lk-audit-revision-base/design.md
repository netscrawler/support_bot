# Design

## Context

- Транзакции — `store.ExecTx(ctx, pool, fn(*sqlcgen.Queries))`; запросы — sqlc из `internal/db/queries/*.sql`.
- Предпосылки: архивирован L1.1 (`lk-api-foundation`): формат ошибки и request_id. Перед apply сверить с кодом (`/opsx:update`).
- Учёток ещё нет (L1.3), поэтому актор аудита — структура, которую заполняют вызывающие; ссылку на учётку добавит L1.3 без внешнего ключа (LK-USR-04: логин хранится текстом и переживает удаление учётки).

## Goals / Non-Goals

**Goals:** один способ записать изменение с аудитом и ревизией, которым пользуются все следующие изменения.

**Non-Goals:** просмотр и очистка аудита (L9.1), версии DSL (L6.2).

## Decisions

### D1. Таблица `audit_events`
`id bigserial, created_at timestamptz, actor_id uuid null, actor_login text, actor_ip inet null, method text check in (session,token,bot,ctl,system), action text, object_type text, object_key text, result text, details jsonb, request_id text`. Индексы под фильтры L9.1 (`created_at desc`, `actor_id`, `object_type,object_key`). Без внешних ключей: запись переживает удаление учётки и объекта.

### D2. Пакет `internal/audit`
`audit.Actor{ID,Login,IP,Method,OpID}` кладётся в контекст middleware'ами аутентификации (L1.3–L1.5) и ctl. `audit.Write(ctx, q *sqlcgen.Queries, Event)` вызывается внутри того же `ExecTx`, что изменение. Детали строятся функцией `audit.Diff(old, new any, allowed ...string)`: в детали попадают только перечисленные поля. Альтернатива — маскирование по имени ключа — отвергнута требованием LK-AUD-06 («разрешённый перечень, а не маскирование»).

### D3. Аудит отказов
Отказы и конфликты пишутся отдельной транзакцией после отката основной (`audit.WriteStandalone`). Ошибка записи такого события логируется и не меняет ответ клиенту: исходное действие уже отклонено.

### D4. Ревизии
Колонка `revision bigint not null default 1` у каждой новой таблицы ресурсов. Запись: `UPDATE ... SET ..., revision = revision + 1 WHERE id = $1 AND revision = $2 RETURNING revision`; ноль строк → чтение текущей ревизии → 409 (или 404, если объекта нет). Это атомарно без явных блокировок. Помощники `httplib.ETag(type,id,rev)`, `httplib.ParseIfMatch(r, type, id) (rev int64, *HTTPError)`.

### D5. Уточнения при реализации
- Миграция — `012_audit_events.sql`. `result` — одно из `success|denied|conflict|failed` (check в БД).
- Для `ctl` идентификатор операции (`Actor.OpID`) пишется в колонку `request_id`; для HTTP туда идёт request_id запроса из L1.1. `actor_login` у ctl — системный исполнитель.
- `Diff` сериализует старый и новый объект через `encoding/json/v2` и кладёт в детали только поля из перечня, которые изменились: `{"<поле>":{"old":..,"new":..}}`; при создании `old` отсутствует.
- Конфликт ревизии — `store.ErrVersionConflict` (тип с текущей ревизией); 404 — существующий `models.ErrNotFound`. HTTP-слой превращает конфликт в 409 через помощник `httplib`.

## Risks / Trade-offs

- [Аудит в транзакции удлиняет запись] → одна вставка; приемлемо.
- [Разработчик забудет поле в перечне деталей] → поле просто не попадёт в аудит; безопасный отказ.
- [В перечень `Diff` попадёт поле-объект, внутри которого секрет] → объект копируется целиком; в перечень включать только скалярные поля без секретов (замечание security-review).
- [409 против 404 раскрывает существование объекта] → проверка видимости и прав обязана идти до `UpdateRevision` (LK-API-11, LK-API-13).
