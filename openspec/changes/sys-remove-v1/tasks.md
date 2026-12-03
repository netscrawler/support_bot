# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run --new-from-rev=HEAD`.
> Предусловие: S2.1–S2.6 в архиве. Ponytail full. Перед удалением пакета — `codegraph explore "<пакет>"` или `grep -r` по импортам: удалять только код без живых вызывающих.

## 1. Удаление

- [ ] 1.1 Удалить исполнение v1: `internal/processor/pipeline`, `processor.Process`, сбор по карточкам, модели v1 (`Card`, `Pipeline`, `Step`, `Export`, `ReportFormat`, `Report` v1, `UsesPeriod` по тексту), оставшиеся тесты и моки (тесты, сломанные схемой v2, уже удалены в S2.2). Проверка: `go build ./... && go test ./...`.
- [ ] 1.2 Удалить старый экспортёр `internal/exporter/*`, `internal/pkg/text/func_map.go` (если используется только экспортом), шаблоны экспорта. Проверка: `grep -rn "internal/exporter\"\|go-wkhtmltopdf" --include=*.go .` пусто; `go build ./...`.
- [ ] 1.3 Удалить `cmd/live-server` и его задачи в `Taskfile.yml`. Проверка: `task build` собирает `cmd/bot`.
- [ ] 1.4 `go mod tidy`; удалена зависимость `go-wkhtmltopdf`. Проверка: `grep wkhtmltopdf go.mod` пусто.

## 2. Документация

- [ ] 2.1 README и `docs/`: убрать описание формата v1, шаблонов экспорта, live-server; ссылки на DSL v2 и ТЗ. Проверка: `grep -rn "live-server\|access_from_lk\|\"queries\"" README.md docs/*.md` даёт только упоминания в ТЗ.

## 3. Интеграция

- [ ] 3.1 Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run`, вывод приложить.

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `refactor: удаление исполнения v1, старого экспорта и live-server`.
