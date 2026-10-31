-- name: CreateAccount :one
insert into accounts (id, login, display_name, email, source, role, password_hash, must_change_password)
values ($1, $2, $3, $4, $5, $6, $7, $8)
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
