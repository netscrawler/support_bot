# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test <затронутые пакеты> && go tool golangci-lint run --new-from-rev=HEAD`.
> Предусловие: L7.1, L7.2 в архиве. Ponytail full.

## 1. Период

- [ ] 1.1 `period.Resolve` (D1) и его вызов при принятии запуска и в cron. Тесты A25: границы месяца; пояс с DST; очередь через полночь; без `default_period` — `today`; 367 суток, `from ≥ to`, preset с диапазоном — 422; `uses_period: false` с периодом — 422. Проверка: `go test ./internal/models/... ./internal/runqueue/...`.

## 2. Журнал

- [ ] 2.1 OpenAPI `GET lk/runs`, `GET lk/runs/{id}` с двумя проекциями, затем обработчики (D2), фильтры и пагинация. Тесты: чужой preview скрыт; viewer видит только свои; после понижения test/manual — 404; ошибка без SQL. Проверка: `go test ./internal/api/http/...` и контрактный тест.

## 3. Интеграция

- [ ] 3.1 Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run`, вывод приложить. A25 — в части периодов; остаток — L9.3.
- [ ] 3.2 `/security-review` (видимость журнала), замечания устранены.

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `feat(runs): период запуска и журнал в ЛК`.
