# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test <затронутые пакеты> && go tool golangci-lint run --new-from-rev=HEAD`.
> Предусловие: ЛК-7, S5.1, EXP-5, EXP-6 в архиве. Ponytail full. Сгенерированный код не править.

## 1. Хранение и компиляция

- [ ] 1.1 Миграция `NNN_script_versions.sql` (`revision`, `script_versions`, `script_names`) в `sqlc.yaml`, `task generate`; пометка о ручном накате. Проверка: `go build ./...`.
- [ ] 1.2 Компиляция без исполнения (D1). Тесты: ошибка со строкой; скрипт с `os.exit` компилируется и не исполняется. Проверка: `go test ./internal/processor/lua/...`.

## 2. Сервис и маршруты

- [ ] 2.1 Сервис скриптов (D2) и `ctl script` через него (D3); места использования через `internal/deps`. Тесты A21: viewer и editor не меняют библиотеку; откат проходит компиляцию; удаление используемого — 409; имя удалённого занято. Проверка: `go test ./internal/service/... ./internal/cli/...`.
- [ ] 2.2 OpenAPI `lk/scripts`, версии, diff, rollback; обработчики с правами, `If-Match`, аудитом. Проверка: `go test ./internal/api/http/...` и контрактный тест.

## 3. Интеграция

- [ ] 3.1 Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run`, вывод приложить. A21 закрыт.
- [ ] 3.2 `/security-review` (LK-LUA-05: код песочницы), замечания устранены.

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `feat(lk): библиотека Lua-скриптов`.
- На БД разработки накатить миграцию вручную.
