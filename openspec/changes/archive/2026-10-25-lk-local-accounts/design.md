# Design

## Context

- Пользователи бота — таблица `users` (`001_create_tables.sql`) с ролями `primary/admin/user` и Telegram ID. Она не трогается здесь и удаляется в L3.2 (LK-TG-05).
- `internal/pkg/secret` регистрирует секреты для вычистки из логов (`secret.Register`, `secret.Redact`).
- CLI — `internal/cli/ctl.go` (подкоманды `apply`, `export`, `secret`, `link`).
- Предпосылки: архивированы L1.1, L1.2. Перед apply сверить с кодом (`/opsx:update`).

## Goals / Non-Goals

**Goals:** проверка учётных данных и защита от перебора; первый admin.

**Non-Goals:** сессии и cookie (L1.4), роли и матрица прав (L1.6), LDAP (L2.2), CRUD учёток (L2.1).

## Decisions

### D1. Таблица `accounts`
`id uuid pk, login text unique (уже lower-case), display_name, email, source text check in (local,ldap), role text check in (admin,editor,viewer), permissions text[] default '{}', password_hash text null, must_change_password bool, failed_logins int, locked_until timestamptz null, disabled bool, last_login_at, created_at, revision bigint`. Поля LDAP (objectGUID, DN, группы) добавит L2.2. Уникальность по `login` достаточна, потому что логин хранится уже нормализованным; для LDAP-логинов (до 256 символов) правило то же.

### D2. Хеширование
`internal/auth/password.go`: формат PHC `$argon2id$v=19$m=65536,t=3,p=1$<salt>$<hash>`, сравнение `subtle.ConstantTimeCompare`. Для несуществующего логина проверяется заранее вычисленный фиктивный хеш с теми же параметрами, чтобы время ответа не выдавало существование логина. Параметры читаются из хеша, поэтому будущее повышение стоимости не ломает старые хеши.

### D3. Блокировка
В одной транзакции: `SELECT ... FOR UPDATE` учётки → проверка `locked_until` → проверка пароля → обновление счётчика (`failed_logins+1`, при 5 → `locked_until=now()+15m`, счётчик 0). Если `locked_until` в прошлом — счётчик считается сброшенным. Счётчик и `last_login_at` не меняют `revision` (resource-revisions).

### D4. Rate-limit по IP
Скользящее окно в памяти процесса (`map[ip][]time`, очистка по таймеру) — один экземпляр процесса (LK-JOB-08). `auth.ClientIP(r, trustedProxies)` разбирает `Forwarded`/`X-Forwarded-For` справа налево, пока адрес в доверенных CIDR. Тот же помощник используют аудит и rate-limit других маршрутов. Хранение в БД отвергнуто: лишняя нагрузка на каждый вход, гарантия одного процесса есть.

### D5. `ctl user create`
Пароль из stdin (без эха, если терминал); учётка `source=local`, `must_change_password=true`; аудит со способом `ctl`. Повтор с существующим логином — ошибка.

### D6. Уточнения при реализации
- Миграция `013_accounts.sql`.
- До L1.4 успешный `POST /api/v1/auth/login` отвечает 204 без тела; L1.4 заменит ответ выдачей сессии. Маршрут регистрируется только при `lk.enabled`.
- Тело `{login,password}` через строгий `httplib.Decode`. Логин неверного формата обрабатывается как неизвестный (фиктивная проверка хеша, 401), чтобы формат не отличал ответ.
- Учётка `source=ldap` (появится в L2.2) локальным паролем не входит: тот же 401.
- Неудача обновляет счётчик и пишет аудит в той же транзакции, и транзакция **коммитится**, а вызывающему возвращается `ErrInvalidCredentials`. Причина (`unknown_login|bad_password|locked|disabled|not_local`) — только в деталях аудита, действие `auth.login`, результат `denied`; успех — `success`. Актор: ID учётки (или пусто), введённый нормализованный логин, IP из `ClientIP`, способ `session`.
- Rate-limit считает все попытки входа с IP, включая успешные, и стоит до разбора тела.
- По итогам security-review: `ClientIP` читает только `X-Forwarded-For`, а `Forwarded` не учитывает. Если доверять обоим заголовкам, клиент подделывает тот, который прокси не перезаписывает (nginx/Caddy/Traefik дописывают только XFF и пропускают клиентский `Forwarded`), и обходит лимит по IP. Прокси перед ЛК должен дописывать `X-Forwarded-For`.

## Risks / Trade-offs

- [argon2id 64 MiB на вход нагружает память при всплеске] → лимит 20/мин на IP; при необходимости — семафор на одновременные проверки (решение при нагрузочном тесте L9.4).
- [Rate-limit теряется при рестарте] → допустимо: окно одна минута.
