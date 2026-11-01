-- name: CreateAccount :one
insert into accounts (id, login, display_name, email, source, role, password_hash, permissions, must_change_password)
values ($1, $2, $3, $4, $5, $6, $7, $8, $9)
returning id;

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
