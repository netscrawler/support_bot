# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test <затронутые пакеты> && go tool golangci-lint run --new-from-rev=HEAD`.
> Предусловие: E5.2, SYS-3 в архиве. Ponytail full. Сгенерированный код не править.

## 1. Хранение

- [ ] 1.1 Миграция `NNN_live_results.sql` (D1) в `sqlc.yaml`, `task generate`; `live` в схеме DSL v2; пометка о ручном накате. Проверка: `go test ./internal/dsl/...`.

## 2. View

- [ ] 2.1 Кеш, ключ набора и склейка (D1). Тесты E13: два зрителя в пределах TTL — один запуск; одновременные — склейка; после TTL — новый запуск, прежний результат с пометкой; смена revision — новый ключ. Проверка: `go test ./internal/runqueue/...`.
- [ ] 2.2 Исполнение `view` (D3): предки всех выходов, html одного узла, без доставки, dedup и версий; `evaluation=false` — «нет данных». Проверка: `go test ./internal/pipeline/...`.
- [ ] 2.3 Лимиты (D2): один `view` на учётку с отменой предыдущего, половина слотов, 429 с `Retry-After`, очистка (D4). Тесты E14: второй запрос отменяет первый; cron получает слот при очереди `view`. Проверка: `go test ./internal/runqueue/...`.

## 3. Маршрут

- [ ] 3.1 OpenAPI `POST dashboards/{node_id}/live`, затем обработчик: доступ по отчёту (viewer тоже), `live_disabled`, проверка параметров, 200/202, `WriteDashboard`. Тесты E13 и E14: без доступа — 404; без `live.enabled` — 409. Проверка: `go test ./internal/api/http/...` и контрактный тест.

## 4. Интеграция

- [ ] 4.1 Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run`, вывод приложить. E13, E14 закрыты.
- [ ] 4.2 `/security-review` (живые запросы зрителей), замечания устранены.

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `feat(export): живой дашборд`.
- На БД разработки накатить миграцию вручную.
