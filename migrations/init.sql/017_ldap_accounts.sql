-- Сохраняем AD-идентичность отдельно от изменяемого логина.
alter table accounts
  add column object_guid uuid unique,
  add column dn text,
  add column ad_groups jsonb,
  add column ad_checked_at timestamptz;

-- Роль none допустима только для LDAP и блокирует доступ до сопоставления групп.
alter table accounts drop constraint accounts_role_check;
alter table accounts add constraint accounts_role_check
  check (role in ('admin', 'editor', 'viewer')
         or (source = 'ldap' and role = 'none'));

-- Удалённый GUID остаётся запрещённым до явного действия администратора.
create table ldap_tombstones (
  id uuid primary key,
  object_guid uuid not null unique,
  login text not null,
  deleted_at timestamptz not null default now(),
  deleted_by uuid references accounts(id) on delete set null
);
