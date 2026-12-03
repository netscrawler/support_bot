# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test <затронутые пакеты> && go tool golangci-lint run --new-from-rev=HEAD`.
> Предусловие: L6.1–L6.3 в архиве. Ponytail full.

## 1. ctl

- [ ] 1.1 `ctl apply` через сервис создания (D1): create-only, выключенный импорт с предупреждением, встроенные сущности с проверкой содержимого, пакетная обработка и код выхода. Тесты A13: повтор — ошибка; конфликт крона с ключом; три файла с ошибкой во втором. Проверка: `go test ./internal/cli/...`.
- [ ] 1.2 Аудит `ctl` для `apply`, `script`, `secret`, `user create`, `connections import`. Тест: запись со способом `ctl`, без аргументов и значений. Проверка: `go test ./internal/cli/...`.

## 2. Бот

- [ ] 2.1 Кроны и чаты в боте через сервисы с ревизией (D2). Тест: устаревший колбэк — сообщение о конфликте, изменения нет. Проверка: `go test ./internal/tg_bot/...`.

## 3. Интеграция

- [ ] 3.1 README про create-only `ctl apply`. Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run`, вывод приложить. A13 закрыт.

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `feat(cli): ctl apply только создаёт, аудит ctl и бота`.
