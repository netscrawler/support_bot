# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test <затронутые пакеты> && go tool golangci-lint run --new-from-rev=HEAD`.
> Предусловие: L1.1–L2.1 в архиве. Ponytail full. Сгенерированный код не править.

## 1. Конфиг и хранение

- [x] 1.1 Секция `lk.ldap` в конфиге, запрет режима без TLS, описание в `config.example.yaml`. Тест: `plain` не проходит `Validate`. Проверка: `go test ./internal/config/...`.
- [x] 1.2 Миграция `NNN_ldap_accounts.sql` (D3) в `sqlc.yaml`, запросы, `task generate`; пометка о ручном накате. Проверка: `go build ./...`.

## 2. Клиент LDAP

- [x] 2.1 `internal/auth/ldap` (D1, D2), имитатор `Directory` для тестов, `go get github.com/go-ldap/ldap/v3`. Тесты на имитаторе и на фильтре: экранирование RFC 4515; nested и primary group; ошибка чтения групп — ошибка; перебор серверов при недоступном первом. Проверка: `go test ./internal/auth/ldap/...`.

## 3. Вход

- [x] 3.1 Ldap-ветка входа (D4): создание по objectGUID, обновление профиля, приоритет local, коллизия, 503 при недоступности, `no_role` до L2.3. Тесты сценариев спеки на имитаторе. Проверка: `go test ./internal/auth/...`.
- [x] 3.2 Tombstone при удалении ldap-учётки; OpenAPI и обработчики `ldap-tombstones` с аудитом. Тест: вход после удаления отклонён, после снятия tombstone — создаётся новая учётка. Проверка: `go test ./internal/auth/... ./internal/api/http/...`.

## 4. Интеграция

- [x] 4.1 Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run`, вывод приложить. A05 — в объёме входа; остаток — L2.3.
- [x] 4.2 `/security-review`, замечания устранены. Результат: `security-review.md`.

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `feat(auth): вход через Active Directory`.
- На существующую БД разработки вручную накатить `migrations/init.sql/017_ldap_accounts.sql`; файлы `init.sql` автоматически применяются только при первом запуске пустой БД. Перед выпуском — smoke-тест с тестовым AD.
