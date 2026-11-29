# Security review: LDAP login

Reviewed: LDAP configuration and transport, authentication and group lookup, account creation, tombstones, HTTP routing, and audit.

- TLS is mandatory (`ldaps` or `starttls`), verifies the server certificate against system and optional configured CAs, and requires TLS 1.2 or newer.
- Login values are escaped in LDAP filters; empty passwords are rejected before LDAP I/O. Local accounts take priority over LDAP, and an AD object cannot take over another account's normalized login.
- Group lookup fails closed on errors, filters results to AD `group` objects, and includes ancestors of the primary group.
- Connection failures during bind/search now try the next configured server within the shared timeout and produce `ldap_unavailable` (HTTP 503). Invalid user credentials remain a 401 denial.
- LDAP accounts with role `none` cannot receive a session. Deletion inserts a GUID tombstone in the account-deletion transaction. Tombstone removal is audited and requires `users.manage` at the HTTP route.
- Bind password is registered for log redaction; error responses do not include it.

Findings addressed: network errors after connecting were previously reported as internal errors, and the group filters accepted non-group objects. The review also found missing ancestors of the primary group and a race on concurrent first logins; both were fixed. Regression tests cover both. No remaining finding in this review. Live AD and an existing PostgreSQL database were unavailable for an integration smoke test; these steps remain in `tasks.md` for deployment.
