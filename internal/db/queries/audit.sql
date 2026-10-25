-- name: InsertAuditEvent :exec
insert into audit_events (actor_id, actor_login, actor_ip, method, action, object_type, object_key, result, details, request_id)
values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);
