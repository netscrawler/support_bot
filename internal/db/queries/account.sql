-- name: CreateAccount :one
insert into accounts (id, login, display_name, email, source, role, password_hash, permissions, must_change_password)
values ($1, $2, $3, $4, $5, $6, $7, $8, $9)
returning id;

-- name: GetAccountByLogin :one
-- Inspect local priority without holding a row lock during the LDAP request.
select id, source, disabled from accounts where login = $1;

-- name: GetAccountByLoginForUpdate :one
select id, login, display_name, email, role, source, permissions, password_hash, must_change_password, failed_logins, locked_until, disabled
from accounts where login = $1 for update;

-- name: GetAccountByIDForUpdate :one
select id, login, display_name, email, role, source, permissions, password_hash, must_change_password, failed_logins, locked_until, disabled
from accounts where id = $1 for update;

-- name: ChangeAccountPassword :exec
update accounts set password_hash = $2, must_change_password = false where id = $1;

-- name: ResetAccountPassword :exec
update accounts set password_hash = $2, must_change_password = true, failed_logins = 0, locked_until = null where id = $1;

-- name: RecordLoginFailure :exec
update accounts set failed_logins = $2, locked_until = $3 where id = $1;

-- name: RecordLoginSuccess :exec
update accounts set failed_logins = 0, locked_until = null, last_login_at = $2 where id = $1;

-- LK users admin queries: paged listing, If-Match edits, locking and deletion.

-- name: ListAccounts :many
select id, login, display_name, email, source, role, permissions, disabled,
       must_change_password, failed_logins, locked_until, last_login_at, created_at, revision
from accounts
where (sqlc.narg('q')::text is null
       or login ilike '%' || sqlc.narg('q')::text || '%'
       or display_name ilike '%' || sqlc.narg('q')::text || '%'
       or email ilike '%' || sqlc.narg('q')::text || '%')
  and (sqlc.narg('source')::text is null or source = sqlc.narg('source')::text)
  and (sqlc.narg('role')::text is null or role = sqlc.narg('role')::text)
  and (sqlc.narg('disabled')::boolean is null or disabled = sqlc.narg('disabled')::boolean)
order by login
limit sqlc.arg('limit') offset sqlc.arg('offset');

-- name: CountAccounts :one
select count(*)
from accounts
where (sqlc.narg('q')::text is null
       or login ilike '%' || sqlc.narg('q')::text || '%'
       or display_name ilike '%' || sqlc.narg('q')::text || '%'
       or email ilike '%' || sqlc.narg('q')::text || '%')
  and (sqlc.narg('source')::text is null or source = sqlc.narg('source')::text)
  and (sqlc.narg('role')::text is null or role = sqlc.narg('role')::text)
  and (sqlc.narg('disabled')::boolean is null or disabled = sqlc.narg('disabled')::boolean);

-- name: GetAccountByID :one
select id, login, display_name, email, source, role, permissions, disabled,
       must_change_password, failed_logins, locked_until, last_login_at, created_at, revision
from accounts where id = $1;

-- name: GetAccountRevision :one
select revision from accounts where id = $1;

-- name: UpdateAccountByAdmin :one
update accounts
set display_name = $2,
    email        = $3,
    role         = $4,
    permissions  = $5,
    disabled     = $6,
    revision     = revision + 1
where id = $1 and revision = $7
returning revision;

-- name: DeleteAccount :execrows
delete from accounts where id = $1;

-- name: UnlockAccount :exec
update accounts set failed_logins = 0, locked_until = null where id = $1;

-- name: LockEnabledLocalAdmins :many
-- Порядок id делает захват блокировок детерминированным: встречные
-- понижения последних админов не порождают deadlock.
select id from accounts where source = 'local' and role = 'admin' and not disabled order by id for update;

-- name: CountEnabledLocalAdmins :one
select count(*) from accounts where source = 'local' and role = 'admin' and not disabled;

-- LDAP identity and tombstones.

-- name: LockLDAPGUID :exec
-- Serialize first logins for one GUID so both transactions cannot insert it.
select pg_advisory_xact_lock(hashtextextended($1::uuid::text, 0));

-- name: GetLDAPAccountByGUIDForUpdate :one
select id, login, display_name, email, role, permissions, disabled, object_guid, dn, ad_groups, ad_checked_at
from accounts where source = 'ldap' and object_guid = $1 for update;

-- name: CreateLDAPAccount :one
insert into accounts (id, login, display_name, email, source, role, object_guid, dn, ad_groups, ad_checked_at)
values ($1, $2, $3, $4, 'ldap', 'none', $5, $6, $7, $8)
returning id;

-- name: UpdateLDAPAccount :exec
update accounts
set login = $2, display_name = $3, email = $4, dn = $5, ad_groups = $6,
    ad_checked_at = $7, revision = revision + 1
where id = $1 and source = 'ldap';

-- name: GetLDAPAccountForDeletion :one
select object_guid, login from accounts where id = $1 and source = 'ldap' for update;

-- name: CreateLDAPTombstone :exec
insert into ldap_tombstones (id, object_guid, login, deleted_by)
values ($1, $2, $3, $4)
on conflict (object_guid) do nothing;

-- name: HasLDAPTombstone :one
select exists(select 1 from ldap_tombstones where object_guid = $1);

-- name: ListLDAPTombstones :many
select id, object_guid, login, deleted_at, deleted_by
from ldap_tombstones
order by deleted_at desc, id desc
limit $1 offset $2;

-- name: CountLDAPTombstones :one
select count(*) from ldap_tombstones;

-- name: DeleteLDAPTombstone :execrows
delete from ldap_tombstones where id = $1;
