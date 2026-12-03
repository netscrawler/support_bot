# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test <затронутые пакеты> && go tool golangci-lint run --new-from-rev=HEAD`.
> Предусловие: E1.1–E1.5 в архиве. Ponytail full.

## 1. Ассеты

- [ ] 1.1 `assets/js/echarts.min.js` 5.6.0 с указанием версии и лицензии в `assets/README.md`, `embed`; `init.js` (D1, D3). Проверка: `go build ./...`.

## 2. Опции

- [ ] 2.1 Построители опций для 14 видов через реестр видов (D2), легенда, высоты, палитра, ось X по типу, `animation:false`, форматы в поле `fmt`. Golden-тесты JSON опций на фикстуре каждого вида; в опциях нет функций и строк-функций. Проверка: `go test ./internal/export/render/html/...`.
- [ ] 2.2 Вывод графиков в html и хеши скриптов (D4). Тест: хеши `echarts.min.js` и `init.js` в `ScriptHashes`; опции экранированы. Проверка: `go test ./internal/export/render/html/...`.

## 3. Интеграция

- [ ] 3.1 Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run`, вывод приложить. Отрисовка в браузере и сравнение JS-форматтера с Go проверяются в E1.7 (нужен chromium). E02 — кроме CSP-заголовков (E5.2).
- [ ] 3.2 `/security-review` (скрипты в html), замечания устранены.

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `feat(export): графики на ECharts`.
