# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test <затронутые пакеты> && go tool golangci-lint run --new-from-rev=HEAD`.
> Предусловие: S2.1–S2.3 в архиве. Ponytail full.

## 1. Lua

- [ ] 1.1 Преобразование `table.Table` ↔ Lua в двух формах (D1). Тесты: порядок колонок сохраняется; массив записей → порядок первого появления; типы по значениям. Проверка: `go test ./internal/pkg/lua/...`.
- [ ] 1.2 Исполнитель `xf.lua`, проверка `outputs` (D2), `lua_failed`, `table_name_conflict` при исполнении; метрики Lua по имени скрипта без имени отчёта. Тесты по сценариям спеки, включая занятое имя и тип колонки. Проверка: `go test ./internal/pipeline/... ./internal/processor/lua/...`.

## 2. Проверка и ошибки

- [ ] 2.1 Исполнитель `qa.assert` (D3). Тесты: `fail` останавливает с текстом `message`; `warn` даёт `warned` и продолжает; две строки — `sql_failed`. Проверка: `go test ./internal/pipeline/...`.
- [ ] 2.2 `NodeError` и маппинг кодов (D4). Тесты: текст `sql_failed` не содержит SQL; `Cause` в логе без секретов; таймаут контекста → `timeout`. Проверка: `go test ./internal/pipeline/...`.

## 3. Интеграция

- [ ] 3.1 Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run`, вывод приложить. S07 — в части кодов узлов и `qa.assert`; `partial` — S2.5.
- [ ] 3.2 `/security-review` (Lua-песочница — граница безопасности), замечания устранены.

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `feat(pipeline): узлы xf.lua и qa.assert`.
