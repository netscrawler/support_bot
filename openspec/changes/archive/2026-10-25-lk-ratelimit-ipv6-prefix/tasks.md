# Tasks

> Проверка после каждой задачи: `CGO_ENABLED=1 go build ./... && go test ./internal/auth/... && go tool golangci-lint run --new-from-rev=HEAD`.
> Ponytail full. Сгенерированный код не править.

## 1. Лимитер

- [x] 1.1 Ключ `RateLimiter` — префикс: IPv4 /32, IPv6 /64 (D1); `Middleware`, `ClientIP` и аудит не меняются. Тесты: 21 попытка с разных адресов одной /64 → 21-я отклонена; две разные /64 считаются отдельно; IPv4 по-прежнему по адресу; `Cleanup` работает с новым ключом. Проверка: `go test ./internal/auth/...`.

## 2. Интеграция

- [x] 2.1 Полная проверка `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run`, вывод приложить.
- [x] 2.2 `/security-review` (граница аутентификации, LK-NFR-02), замечания устранены.

## Workflow follow-up

- `code-simplifier` на изменённых файлах, затем повторная проверка.
- `/opsx:archive`, затем коммит `fix(auth): лимит попыток входа по IPv6-подсети /64`.
