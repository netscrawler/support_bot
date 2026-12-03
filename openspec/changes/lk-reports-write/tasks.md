# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test <затронутые пакеты> && go tool golangci-lint run --new-from-rev=HEAD`.
> Предусловие: ЛК-1…ЛК-5, SYS-1…SYS-4 в архиве. Ponytail full. Сгенерированный код не править.

## 1. Хранение

- [ ] 1.1 Миграция `NNN_report_names_versions.sql` (D1, D2) в `sqlc.yaml`, `task generate`; пометка о ручном накате. Проверка: `go build ./...`.

## 2. Сервис

- [ ] 2.1 Проверка при сохранении (D3): `dsl.Validate` + ссылки в транзакции с `FOR SHARE`, `nothing_to_deliver`, крон при обязательном параметре. Тесты: удалённый получатель — 422 с путём; URL с userinfo — 422; вид подключения — `connection_kind_mismatch`; проверка не вызывает коллекторы (мок без ожиданий). Проверка: `go test ./internal/service/...`.
- [ ] 2.2 Создание и правка с версиями, реестром имён, связями и расписанием (D1, D2, D4). Тесты на `pgxmock`: `active: true` — 422; `Sales`/`sales` — 409; конкурентные `Foo`/`foo` — один успех; идентичное сохранение — новая версия; два PUT с одним ETag — один 409. Проверка: `go test ./internal/service/... ./internal/store/...`.

## 3. Маршруты

- [ ] 3.1 OpenAPI `POST/PUT lk/reports`, `validate` двух видов, затем обработчики с аудитом. Тесты A09 (кроме access) и A35: v1 — 422; ошибки `/nodes/<i>/...`; `x-ui` сохраняется и попадает в версию. Проверка: `go test ./internal/api/http/...` и контрактный тест.

## 4. Интеграция

- [ ] 4.1 Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run`, вывод приложить. A35 закрыт; A09 и A26 — кроме частей L6.3.

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `feat(lk): создание и правка отчётов`.
- На БД разработки накатить миграцию вручную.
