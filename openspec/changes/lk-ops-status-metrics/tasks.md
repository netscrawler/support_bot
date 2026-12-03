# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test <затронутые пакеты> && go tool golangci-lint run --new-from-rev=HEAD`.
> Предусловие: L9.1 в архиве. Ponytail full.

## 1. Диагностика и готовность

- [ ] 1.1 `status.Collect` (D1), OpenAPI и обработчик `GET lk/system/status` (только admin). Тест A24: нет паролей, DSN и адресов при настроенных LDAP и подключениях. Проверка: `go test ./internal/api/http/...` и контрактный тест.
- [ ] 1.2 `/readyz` (D2). Тесты A24: без БД, хранилища, блокировки или загрузки расписаний — не готов; отказ AD — готов. Проверка: `go test ./internal/metrics/... ./internal/app/...`.

## 2. Метрики

- [ ] 2.1 Удаление меток `report`/`card`, удаление метрики последнего успеха (D3); новые метрики очереди, планировщика, LDAP, хранилища, входов, HTTP ЛК по шаблону; `docs/metrics.md`. Тест: ни одна метрика `/metrics` после сценария запуска не содержит меток `report`, `login`, `token`, `ip`. Проверка: `go test ./internal/metrics/...`.

## 3. Очистки и конфиг

- [ ] 3.1 Сводный планировщик очисток (D4). Тест: ошибка очистки видна в диагностике, повторяется, сроки в запросах проверяются независимо. Проверка: `go test ./internal/...` затронутых пакетов.
- [ ] 3.2 `config.example.yaml`: все настройки этапов ЛК, SYS и EXP с умолчаниями (`lk.*`, `ldap`, `report_timezone`, `jobs.*`, `storage.*`, `run.*`, `retention.*`, `duckdb.*`, `export.*`); тест «пример конфига проходит `config validate`». Проверка: `sbot config validate -config config/config.example.yaml`.

## 4. Интеграция

- [ ] 4.1 Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run`, вывод приложить. A24 — в части диагностики, готовности и меток; остаток — L9.4.

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `feat(ops): диагностика, готовность и метрики без имён отчётов`.
