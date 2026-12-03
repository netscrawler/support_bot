# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test <затронутые пакеты> && go tool golangci-lint run --new-from-rev=HEAD`.
> Предусловие: L8.1 в архиве. Ponytail full.

## 1. Аудит

- [ ] 1.1 OpenAPI `GET lk/audit`, затем обработчик (только admin, фильтры, пагинация, неизвестный фильтр — 400). Тесты сценариев спеки. Проверка: `go test ./internal/api/http/...` и контрактный тест.
- [ ] 1.2 Ежедневная очистка с `retention.audit` (365d) в конфиге и `config.example.yaml`. Тесты A22 на управляемых часах: 364 дня остаются, 366 — удаляются; поиск значений тестовых секретов и паролей по всем `details` аудита после сценариев A01–A21 пуст. Проверка: `go test ./internal/audit/...`.

## 2. Интеграция

- [ ] 2.1 Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run`, вывод приложить. A22 закрыт.

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `feat(audit): просмотр и срок хранения аудита`.
