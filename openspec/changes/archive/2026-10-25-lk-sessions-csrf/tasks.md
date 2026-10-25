# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test <затронутые пакеты> && go tool golangci-lint run --new-from-rev=HEAD`.
> Предусловие: L1.1–L1.3 в архиве. Ponytail full. Сгенерированный код не править.

## 1. Хранение

- [x] 1.1 Миграция `NNN_sessions.sql` (D1) в `sqlc.yaml`, запросы `session.sql`, `task generate`; пометка о ручном накате. Проверка: `go build ./...`.
  - На БД разработки накатить вручную: `psql ... -f migrations/init.sql/014_sessions.sql`; коммитить через `git add -f`.

## 2. Сессии и CSRF

- [x] 2.1 Создание сессии при входе, cookie, лимит 20 с вытеснением и аудитом (D1, D4). Тесты на `pgxmock`: флаги cookie; в БД хеш; 21-й вход вытесняет самую давнюю; `cookie_secure=false` снимает `Secure`. Проверка: `go test ./internal/auth/...`.
- [x] 2.2 Middleware `Authenticate` со сроками на управляемых часах (D2). Тесты: 8 ч простоя и 7 дней — 401 на границах; отключённая учётка — 401. Проверка: `go test ./internal/auth/...`.
- [x] 2.3 Middleware `CSRF` и `Origin` (D3), вход без CSRF со сбросом присланной сессии. Тесты: без токена — 403; чужой Origin — 403; вход со старой cookie без CSRF — успех и новый ID. Проверка: `go test ./internal/auth/... ./internal/api/http/...`.

## 3. Маршруты

- [x] 3.1 OpenAPI для `login` (с cookie), `logout`, `me`, `sessions`, `sessions/{id}`; затем обработчики. Тесты: logout удаляет сессию и очищает cookie, неизвестная cookie → 204; удаление своей сессии; чужая сессия → 404; `me` содержит роль и CSRF. Проверка: `go test ./internal/api/http/...` и контрактный тест OpenAPI.

## 4. Интеграция

- [x] 4.1 Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run`, вывод приложить. Приёмка A02 пройдена (Bearer-часть — в L1.5).
- [x] 4.2 `/security-review`, замечания устранены.

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `feat(auth): сессии и защита от CSRF`.
- На БД разработки накатить миграцию вручную.
