# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test <затронутые пакеты> && go tool golangci-lint run --new-from-rev=HEAD`.
> Предусловие: L1.1–L1.4 в архиве. Ponytail full. Сгенерированный код не править.

## 1. Хранение

- [x] 1.1 Миграция `NNN_api_tokens.sql` (D1) в `sqlc.yaml`, запросы, `task generate`; пометка о ручном накате. Проверка: `go build ./...`.
  - На БД разработки накатить вручную: `psql ... -f migrations/init.sql/015_api_tokens.sql`; коммитить через `git add -f`.

## 2. Аутентификация

- [x] 2.1 Bearer в `Authenticate`, `ambiguous_auth`, без отката на cookie, без CSRF (D2). Тесты: действующий токен; истёкший — 401; cookie+Bearer — 400; POST по Bearer без CSRF проходит. Проверка: `go test ./internal/auth/...`.
- [x] 2.2 `RequireSession` и таблица чувствительных операций (D2), `unsupported_auth_method` на login. Тест по таблице: каждая операция по Bearer → 403. Проверка: `go test ./internal/auth/...`.

## 3. Маршруты

- [x] 3.1 OpenAPI для `auth/tokens`, затем обработчики: создание (значение один раз, лимит 20 → 409), список без значения, отзыв (204 повторно, 404 чужой), аудит выдачи и отзыва. Тесты на каждый сценарий спеки. Проверка: `go test ./internal/api/http/...` и контрактный тест.
- [x] 3.2 Ежедневная очистка (D4). Тест: удаляются истёкшие больше суток назад, действующие остаются. Проверка: `go test ./internal/auth/...`.

## 4. Интеграция

- [x] 4.1 Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run`, вывод приложить. A02 закрыт полностью (Bearer без CSRF, конфликт способов); A03 в части токенов, остаток — L1.6.
- [x] 4.2 `/security-review`, замечания устранены.

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `feat(auth): персональные API-токены`.
- На БД разработки накатить миграцию вручную.
