# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test <затронутые пакеты> && go tool golangci-lint run --new-from-rev=HEAD`.
> Ponytail full. Сгенерированный код не править. Требования — `docs/lk/requirements.md`.

## 1. Ошибки и request_id

- [x] 1.1 Расширить `httplib.HTTPError` полями `error`, `request_id`, `fields` и коды для существующих ошибок (D1). Тест: тело ошибки содержит все поля. Проверка: `go test ./internal/pkg/httplib/...`.
- [x] 1.2 Middleware `RequestID` (D2), проброс в логгер запроса. Тесты: валидный входной id сохраняется, с `\n` и длиннее 128 — заменяется. Проверка: `go test ./internal/api/http/...`.
- [x] 1.3 Публичный обработчик отдаёт ошибки в новом формате. Тест: 404 публичной ссылки содержит `error` и `request_id`. Проверка: `go test ./internal/api/http/...`.

## 2. Приём JSON и пагинация

- [x] 2.1 Строгий `httplib.Decode`: 415, 400 на дубли и неизвестные поля, 413 (D3). Табличные тесты на каждый случай. Проверка: `go test ./internal/pkg/httplib/...`.
- [x] 2.2 `ParsePage` и `List[T]` (D4). Тесты: limit 0/201/abc → 400, неизвестный фильтр → 400, пустой список → `{items:[],total:0}`. Проверка: `go test ./internal/pkg/httplib/...`.

## 3. Маршруты, конфиг, OpenAPI

- [x] 3.1 Секция `lk` в конфиге и `Validate` (D7), описание в `config/config.example.yaml` с пометкой про HTTPS-прокси (LK-NFR-01). Тесты: сценарии спеки `config-validation`. Проверка: `go test ./internal/config/...`, `sbot config validate` на примере.
- [x] 3.2 Группы auth/lk, 404 при `lk.enabled=false`, `NoStore` (D5). Тесты: выключенный ЛК → 404 на `/api/v1/auth/me`, публичный маршрут работает; заголовок `no-store` на ответах lk. Проверка: `go test ./internal/api/http/...`.
- [x] 3.3 `docs/lk/openapi.yaml` с компонентами ошибки, пагинации и публичным маршрутом; раздача `GET /api/v1/openapi.yaml`; учёт маршрутов в `Router`; контрактный тест в обе стороны (D6). Проверка: тест падает, если удалить маршрут из OpenAPI, и проходит на полном наборе.

## 4. Интеграция

- [x] 4.1 Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run`, вывод приложить. Приёмка A15 в части лимитов тела, JSON и пагинации пройдена; остаток A15 — в L9.4.
- [x] 4.2 `/security-review` (LK-NFR-02: основа API аутентификации), замечания устранены.

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `feat(api): основа HTTP API личного кабинета`.
