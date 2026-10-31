# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test <затронутые пакеты> && go tool golangci-lint run --new-from-rev=HEAD`.
> Предусловие: L1.1–L1.5 в архиве. Ponytail full. Сгенерированный код не править.

## 1. Права

- [x] 1.1 `internal/auth/matrix.go`, регистрация маршрутов lk с обязательным правом, существующие маршруты auth/lk переведены (D1). Тест: маршрут каждой роли отвечает по матрице; тестовый маршрут без права не собирается. Проверка: `go test ./internal/auth/... ./internal/api/http/...`.
- [x] 1.2 `auth.Visible` и `store.GetVisible` (D2). Тест: невидимый объект → 404 до чтения ETag. Проверка: `go test ./internal/store/...`.
- [x] 1.3 Описание ролей в `docs/lk/openapi.yaml`: editor — доверенная роль, границы полномочий (LK-ROLE-04, LK-ROLE-07). Проверка: контрактный тест OpenAPI зелёный.

## 2. Пароли

- [x] 2.1 OpenAPI для `auth/password` и `lk/users/{id}/reset-password`, затем обработчики (D3), аудит. Тесты: смена завершает другие сессии и токены и меняет текущую cookie и CSRF; неверный текущий — 401; сброс себе — 409; сброс снимает блокировку. Проверка: `go test ./internal/auth/... ./internal/api/http/...`.
- [x] 2.2 Middleware `password_change_required` (D4). Тест: первый вход admin из `ctl user create` — 403 на маршрут lk, после смены — 200. Проверка: `go test ./internal/auth/...`.

## 3. Интеграция

- [x] 3.1 Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run`, вывод приложить. A01 закрыт (первый вход), A03 закрыт, A04 — для готовых маршрутов; остаток A04 — в L9.4.
- [x] 3.2 `/security-review`, замечания устранены. Итог: блокеров нет; единственная некритичная находка — отсутствие отдельного rate-limit на неверный текущий пароль в `POST /auth/password` (маршрут требует действующую сессию, перебор на login закрыт лимитером L1.3) — принято осознанно.

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `feat(auth): матрица ролей и управление паролями`.
