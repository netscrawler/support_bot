# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test <затронутые пакеты> && go tool golangci-lint run --new-from-rev=HEAD`.
> Предусловие: L6.1 в архиве. Ponytail full.

## 1. Версии

- [ ] 1.1 `dsl.Diff` (D1). Тесты: `null` против отсутствия; массив целиком; экранирование `~` и `/` в ключах; сортировка путей. Проверка: `go test ./internal/dsl/...`.
- [ ] 1.2 OpenAPI и обработчики `versions`, `versions/{version}`, `diff`, `rollback` (D2) с `If-Match` и аудитом. Тесты A10: версии 1, 2, 3 и откат на 1 дают 4; удалённая зависимость — 422; откат не меняет доступ. Проверка: `go test ./internal/api/http/...` и контрактный тест.

## 2. Интеграция

- [ ] 2.1 Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run`, вывод приложить. A10 — в части версий; остаток — L6.3.

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `feat(lk): версии отчётов, diff и откат`.
