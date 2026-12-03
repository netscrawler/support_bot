# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test <затронутые пакеты> && go tool golangci-lint run --new-from-rev=HEAD`.
> Предусловие: ЛК-7, S5.1 в архиве. Ponytail full. Сгенерированный код не править.

## 1. Хранение

- [ ] 1.1 Миграция `NNN_dashboard_versions.sql` (D1) в `sqlc.yaml`, `task generate`; `history` в схеме DSL (D4); пометка о ручном накате. Проверка: `go test ./internal/dsl/...`.
- [ ] 1.2 Карта кликов в документе (D2). Тест: только поля действий, только показанные строки. Проверка: `go test ./internal/export/document/...`.

## 2. Версии

- [ ] 2.1 Сохранение версии после рендера html у `cron`/`manual`, признак `defaults`, квота; итог с версией (L7.5): без получателей — `succeeded`, доставки упали — `partial`. Тесты E11: cron и manual создают, web, lk, view, test, preview, public, cleanup и skipped — нет; правка layout не меняет старые версии. Проверка: `go test ./internal/orchestrator/... ./internal/runqueue/...`.
- [ ] 2.2 Срок и число версий (D3). Тесты: 201-я удаляет старейшую; старше 90 дней удаляются ежедневной очисткой. Проверка: `go test ./internal/artifact/...`.

## 3. Интеграция

- [ ] 3.1 Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run`, вывод приложить. E11 — кроме доступа к версиям (E5.2).

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `feat(export): история версий дашборда`.
- На БД разработки накатить миграцию вручную.
