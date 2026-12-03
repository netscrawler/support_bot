# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test <затронутые пакеты> && go tool golangci-lint run --new-from-rev=HEAD`; для задач с браузером дополнительно `task test:chromium` (нужны chromium и Liberation Sans).
> Предусловие: E1.1–E1.6 в архиве. Ponytail full.

## 1. Браузер

- [ ] 1.1 `internal/export/browser`: пул с семафором и пересозданием, настройка `export.chromium_path` и лимит параллелизма в конфиге и `config.example.yaml` (D1). Тест под тегом: убитый процесс chromium — следующий рендер успешен. Проверка: `task test:chromium`.
- [ ] 1.2 Блокировка сети (D2). Тест под тегом: страница с `<img src="http://127.0.0.1:<порт>">` — тестовый сервер не получил запроса. Проверка: `task test:chromium`.

## 2. Пагинация и печать

- [ ] 2.1 `paginate.js` (D3) и печать pdf, скриншоты png (D4). Тесты под тегом: длинная таблица режется с шапкой; вкладка с новой страницы; колонтитулы с подстановкой на каждой странице; длинный текст — `block_too_tall`; число png равно числу страниц pdf. Проверка: `task test:chromium`.
- [ ] 2.2 Сравнение JS-форматтера графиков с `FormatValue` на наборе E04 (D6). Проверка: `task test:chromium`.

## 3. Контракт

- [ ] 3.1 `export.Render` (D5): форматы html, pdf, png, ошибки по форматам, имена артефактов. Тесты: ошибка pdf не отменяет html (без браузера — подменой печати); имена с суффиксами страниц. Проверка: `go test ./internal/export/...` и `task test:chromium`.
- [ ] 3.2 Задача `test:chromium` в `Taskfile.yml`, описание зависимостей (chromium, Liberation Sans) в README. Проверка: команда из README выполняется.

## 4. Интеграция

- [ ] 4.1 Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run` и `task test:chromium`, вывод приложить. E03 закрыт.
- [ ] 4.2 `/security-review` (EXP-SEC-04: chromium-бэкенд), замечания устранены.

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `feat(export): pdf и png через chromium`.
