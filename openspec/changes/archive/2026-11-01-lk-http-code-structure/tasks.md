# Tasks

## 1. Baseline

- [x] 1.1 Before editing code, save baseline patches and full contents of every planned touched file under /tmp/lk-http-code-structure-baseline; verify the manifest covers internal/auth, internal/api/http, internal/pkg/httplib and their tests, and use it to exclude pre-existing WIP from a later commit.

## 2. Atomic auth domain and HTTP adapter transfer

- [x] 2.1 Add domain auth.ValidationError, convert Admin, Groups and permission validation away from httplib.HTTPError, and add the generic validation_failed constructor to internal/pkg/httplib; update domain and httplib tests first or alongside and verify go test ./internal/auth ./internal/pkg/httplib passes.
- [x] 2.2 Create internal/api/http/authmw and move all HTTP auth transport there: Authenticate, session/Bearer extraction, client IP, CSRF, HTTP rate-limit wrapper, RequireSession, RequirePasswordChange, RequirePerm and PermRouter; retain Sessions, principal context, RateLimiter and matrix in auth.
- [x] 2.3 Update every server, handler and test caller in the same block; preserve request context, CSRF, Retry-After, auth/audit flow and route registration, and verify the tree compiles with go test ./internal/auth ./internal/pkg/httplib ./internal/api/http/....
- [x] 2.4 Add or move focused middleware and contract regression tests for session and Bearer auth, RBAC and password-change handling; verify the targeted HTTP tests pass and an import check finds no net/http or httplib import in internal/auth.

## 3. Central LK HTTP error catalog

- [x] 3.1 Create internal/api/http/errors (httperrors) with fixed LK error factories and mappers for auth/Admin/Groups domain errors; add table-driven tests for every status/code/message/fields mapping and verify go test ./internal/api/http/errors passes.
- [x] 3.2 Replace duplicated auth/users/groups handler mappings with the catalog, retaining caller-side logging and safe fallback for unknown errors; verify handler tests cover known mappings and unknown internal errors without leaked domain detail.

## 4. DTO and handler consolidation

- [x] 4.1 Create internal/api/http/dto request/response types and converters for auth/users/groups, including shared GroupRef and token conversion; add serialization tests for pointers, null/[], UTC layout and embedding, then verify go test ./internal/api/http/dto passes.
- [x] 4.2 Replace duplicated local DTO conversions in auth/users/groups handlers with the new DTO package; keep exact JSON responses and verify the affected handler tests pass.
- [x] 4.3 Add private handler helpers for UUID-path 404, principal 401, JSON-warning and common error writing; retain httplib.Decode, pagination and ETag helpers, then verify no duplicated token conversion or error mapping remains in these handlers.

## 5. Contract verification and review

- [x] 5.1 Add or update integration/contract tests demonstrating unchanged routes, status/code/message, headers, ETag, Cache-Control, auth and audit behavior; verify relevant go test ./internal/api/http/... passes with CGO enabled.
- [x] 5.2 Compare the final diff with the baseline manifest and verify generated files, migrations, OpenAPI and unrelated WIP are absent from this change; parent review is required before marking this task complete.
- [x] 5.3 Run the required code-simplifier review over changed files, apply only accepted simplifications with their focused tests, and verify the review result is recorded for parent review.
- [x] 5.4 Run CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run; record the fresh output and obtain parent verification before marking complete.

## Workflow follow-up

- Archive this OpenSpec change only after every tracked task, parent review and required verification are complete.
- Create a Russian conventional commit only after archive, using the baseline comparison to stage only this refactor; stop and report if existing WIP cannot be safely separated.

> Проверка 2026-11-01: `CGO_ENABLED=1 go build ./...` и `CGO_ENABLED=1 go test ./...` завершились с кодом 0; `openspec validate lk-http-code-structure --strict` и `git diff --check` завершились с кодом 0. `go tool golangci-lint run` выявляет только известный baseline: `internal/store/report_store.go:524` (`gocognit`, complexity 59 > 50); новых нарушений в этом изменении нет.
