# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test <затронутые пакеты> && go tool golangci-lint run --new-from-rev=HEAD`.
> Предусловие: L1.1 в архиве. Ponytail full. Сгенерированный код не править: `internal/db/sqlcgen/` — через `task generate`, моки — через `go tool mockery`.

## 1. Хранение

- [x] 1.1 Миграция `migrations/init.sql/NNN_audit_events.sql` (D1), добавить в `sqlc.yaml`; запросы `internal/db/queries/audit.sql`; `task generate`. В `tasks.md` отметка: на БД разработки накатить вручную. Проверка: `task generate` без диффа в несгенерированных файлах, `go build ./...`.
  - На БД разработки накатить вручную: `psql ... -f migrations/init.sql/012_audit_events.sql`. Файл в .gitignore (`migrations/*`) — коммитить через `git add -f`.

## 2. Аудит

- [x] 2.1 Пакет `internal/audit`: `Actor` в контексте, `Write` в транзакции, `Diff` по разрешённому перечню (D2). Тесты на `pgxmock`: запись внутри `ExecTx`; ошибка вставки аудита откатывает транзакцию; поле не из перечня (`password`) не попадает в детали. Проверка: `go test ./internal/audit/...`.
- [x] 2.2 `WriteStandalone` для отказов и конфликтов (D3). Тест: ошибка записи логируется, вызывающий получает исходную ошибку. Проверка: `go test ./internal/audit/...`.

## 3. Ревизии

- [x] 3.1 `httplib.ETag`, `ParseIfMatch` (428, 400 на `*`, слабый и список) и ответ 409 `version_conflict` с текущими `revision` и `ETag` (D4). Табличные тесты. Проверка: `go test ./internal/pkg/httplib/...`.
- [x] 3.2 Помощник условного обновления в `internal/store` (`UPDATE ... WHERE revision = $n`). Тест на `pgxmock`: ноль строк → конфликт, отсутствующий объект → not found. Проверка: `go test ./internal/store/...`.

## 4. Интеграция

- [x] 4.1 Компоненты ошибок 409/428 в `docs/lk/openapi.yaml`. Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run`, вывод приложить. A22 в части отката и секретов пройден; остаток — L9.1.
- [x] 4.2 `/security-review` (аудит — граница LK-NFR-02), замечания устранены.

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `feat(audit): журнал аудита и ревизии ресурсов`.
- На БД разработки накатить новую миграцию вручную.
