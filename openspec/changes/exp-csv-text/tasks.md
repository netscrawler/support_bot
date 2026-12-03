# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test <затронутые пакеты> && go tool golangci-lint run --new-from-rev=HEAD`.
> Предусловие: EXP-1, E2.1, E2.2 в архиве. Ponytail full.

## 1. Рендеры

- [ ] 1.1 `internal/export/render/csv` (D1). Тесты: файл на блок, порядок колонок блока, все строки без лимита, BOM и `;`. Проверка: `go test ./internal/export/render/csv/...`.
- [ ] 1.2 `internal/export/render/text` (D2). Тесты: порядок heading/text/metric; дельта; markdown → `<b>`, `<i>`, `<a>`; `<script>` экранирован. Проверка: `go test ./internal/export/render/text/...`.

## 2. Интеграция

- [ ] 2.1 Форматы `csv` и `text` в `export.Render`. Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run`, вывод приложить. E07 закрыт.

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `feat(export): csv и текстовое сообщение`.
