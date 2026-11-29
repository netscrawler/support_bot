# Design

## Context

- Вход local — L1.3, сессии — L1.4, учётки и группы — L2.1. Таблица `accounts` уже имеет `source`.
- Предпосылки: архивированы L1.1–L2.1. Перед apply сверить с кодом (`/opsx:update`).

## Goals / Non-Goals

**Goals:** интерактивный LDAP-вход и создание учётки.

**Non-Goals:** сопоставления групп с ролями и фоновая перепроверка (L2.3). До L2.3 роль ldap-учётки не вычисляется: вход даёт `no_role`.

## Decisions

### D1. Клиент `internal/auth/ldap`
`github.com/go-ldap/ldap/v3`: `DialURL` для `ldaps`, `StartTLS` для `starttls`, `tls.Config` с CA из конфига, перебор серверов из списка с общим таймаутом. Интерфейс `Directory{Authenticate(login, pw) (User, error); Lookup(guid) (User, error); Groups(dn) ([]Group, error)}` для имитатора в тестах (детерминированный, по требованию раздела 24).

### D2. Группы
Поиск `(member:1.2.840.113556.1.4.1941:=<userDN>)` по base DN + разрешение `primaryGroupID` через `objectSid` домена (SID домена + RID). Группа хранится как `{guid, dn}`. Ошибка любого из двух запросов — ошибка проверки.

### D3. Хранение
`accounts`: `object_guid uuid unique null`, `dn text`, `ad_groups jsonb`, `ad_checked_at timestamptz`. `ldap_tombstones(id uuid, object_guid uuid unique, login text, deleted_at, deleted_by)`. Удаление ldap-учётки в L2.1 дополняется вставкой tombstone в той же транзакции. До L2.3 LDAP-учётка хранится с внутренней ролью `none`: она допустима только для `source=ldap`, не даёт полномочий и не позволяет создать сессию. После успешной проверки пароля вход отвечает `no_role`; L2.3 заменит `none` результатом сопоставления. Значение `none` не принимается в административных запросах назначения роли.

### D4. Порядок выбора источника
Логин нормализуется; если есть local-учётка — только local-ветка. Иначе при включённом LDAP — ldap-ветка. Коллизия: найденный в AD объект с objectGUID ≠ учётки с тем же логином → 401 и аудит `login_collision`.

## Risks / Trade-offs

- [Реальный AD отличается от имитатора] → smoke-тест с тестовым AD перед выпуском (TLS, nested, primary group, disabled, переименование).
