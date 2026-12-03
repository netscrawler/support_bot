# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test <затронутые пакеты> && go tool golangci-lint run --new-from-rev=HEAD` и `task test:chromium`.
> Предусловие: EXP-1, EXP-2 в архиве. Ponytail full.

## 1. Фикстура

- [ ] 1.1 `internal/export/testdata/kitchen` (таблицы + layout) и тест полноты по реестру. Проверка: `go test ./internal/export/...`.

## 2. Сравнения

- [ ] 2.1 Png против растеризованного pdf (D1, D2). Проверка: `task test:chromium`, при провале — путь к diff-картинке.
- [ ] 2.2 Xlsx против html: порядок, тексты, заливки, диаграммы, картинки ненативных видов, ширины (D3). Проверка: `task test:chromium`.
- [ ] 2.3 Тест, что `internal/export/...` не импортирует `go-wkhtmltopdf` и старый `internal/exporter`. Проверка: `go test ./internal/export/...`.

## 3. Интеграция

- [ ] 3.1 Версии chromium, шрифтов и poppler для тестов — в README. Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run` и `task test:chromium`, вывод приложить. E08 закрыт.

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `test(export): проверка единого вида форматов`.
