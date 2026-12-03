# Design

## Context

См. мотивацию в [proposal.md](proposal.md). В `internal/auth` сейчас рядом живут предметные правила (sessions, principal, матрица прав, `RateLimiter`, Admin и Groups) и HTTP-код (`Authenticate`, CSRF, извлечение IP, middleware, `PermRouter`), причём часть ошибок уже создаётся как `httplib.HTTPError`. Обработчики auth/users/groups отдельно сопоставляют одни и те же доменные ошибки со статусами и повторяют wire-DTO, в особенности преобразование токенов.

Контракт из `lk-api`, `lk-local-auth`, `lk-rbac`, `lk-api-tokens` и `lk-sessions` сохраняется: маршруты, статусы, коды, безопасные сообщения, JSON, `null`/`[]`, UTC-время, ETag, `Cache-Control`, аутентификация и аудит не меняются. Миграции, OpenAPI, сгенерированный код и иные модули не входят в изменение.

## Goals / Non-Goals

**Goals:**

- Сделать `internal/auth` транспортно независимой предметной областью без импортов `net/http` и `internal/pkg/httplib`.
- Собрать HTTP-механику аутентификации в одном адаптере и сопоставление ошибок ЛК в одном каталоге.
- Вынести повторяющиеся wire-DTO и конвертеры auth/users/groups, не меняя форму ответа.
- Оставить обработчики тонкими и использовать уже существующие `httplib.Decode`, pagination и ETag.

**Non-Goals:**

- Не менять маршруты, публичные коды/тексты ошибок, политику доступа, аудит, схему БД или OpenAPI.
- Не превращать `internal/api/http/common` в общий пакет и не создавать абстракций без повторного применения.
- Не переносить domain-сентинелы auth в HTTP-пакет и не менять соседние функциональные WIP.

## Decisions

### 1. Направление зависимостей и состав пакетов

`internal/auth` остаётся нижним слоем: principal и контекст, `Sessions.Lookup`/`LookupToken`, `Perm` и матрица ролей, `RateLimiter`, Admin, Groups и доменные ошибки. `auth.ValidationError` несёт поле, стабильный код и безопасное сообщение; проверки Admin, Groups и прав возвращают domain errors, а не `*httplib.HTTPError`.

Новый `internal/api/http/authmw` содержит только HTTP-адаптер: `Authenticate`, разбор Bearer и session-cookie, client IP, CSRF, HTTP-обёртку rate limit, `RequireSession`, `RequirePasswordChange`, `RequirePerm` и `PermRouter`. `internal/api/http/server.go` и обработчики импортируют `authmw` для транспортных точек. Core `RateLimiter` и матрица остаются в `auth`.

Направление импортов: `handlers` и `server` → `authmw`, `httperrors`, `dto`; `authmw` → `auth`, `httperrors`, `httplib`; `httperrors` → `auth`, `models`, `store`, `httplib`; `dto` → domain read models. `auth` не импортирует ни один API/HTTP-пакет. Это исключает цикл, поскольку `httperrors` не вызывается из `auth`.

Альтернатива — оставить middleware в `auth` и вынести только ошибки — отклонена: она оставляет HTTP-зависимость в домене и не даёт выбранного разделения. Альтернатива с одним пакетом `common` отклонена из-за смешения транспорта, DTO и утилит.

### 2. Каталог HTTP-ошибок без записи и логирования

`internal/api/http/errors` с именем пакета `httperrors` создаёт каталог фиксированных ошибок ЛК и mapper domain errors в `*httplib.HTTPError`. Он не принимает `http.ResponseWriter`, не пишет ответ и не логирует. `httplib` сохраняет общий writer, request ID и существующие базовые конструкторы; туда добавляется только общий конструктор `validation_failed`.

В каталоге находятся fixed errors для HTTP-аутентификации и CSRF, а также маппинги sentinels auth/Admin/Groups и `auth.ValidationError`. Обработчик передаёт известную ошибку в mapper; если она не распознана, обработчик логирует исходную ошибку и пишет безопасный `httplib.ErrInternal`. Это сохраняет локальную наблюдаемость непредвиденных ошибок без переноса логирования в каталог.

Альтернатива — возвращать из domain заранее созданные HTTP-ошибки — отклонена: она сохраняет зависимость domain от транспорта. Альтернатива с глобальным mapper для всех HTTP-модулей отклонена: меняются только повторяющиеся ошибки ЛК.

### 3. DTO и приватные helpers обработчиков

Новый `internal/api/http/dto` содержит request/response-структуры и конвертеры только для auth/users/groups. Общими становятся `GroupRef` и преобразование токена; конвертеры явно сохраняют указатели, `null`/`[]`, UTC layout и embedding. DTO не импортирует `authmw` или `httperrors`.

В обработчиках остаются частные helpers для UUID path с 404, principal с 401, JSON decode с предупреждением и общего пути записи ошибок. Они используют существующие `httplib.Decode`, пагинацию и ETag, а не дублируют их. В новый общий API выносится только код, уже применяемый несколькими auth/users/groups обработчиками.

Альтернатива — оставить DTO рядом с каждым обработчиком — отклонена из-за уже продублированного token conversion. Альтернатива — экспортировать универсальный helper-пакет — отклонена: helpers остаются локальными до появления подтверждённого использования за пределами ЛК.

### 4. Переход и совместимость

Перенос выполняется без совместимого wrapper API внутри `auth`: все известные callers (`server`, auth handlers и тесты) обновляются в одном атомарном блоке вместе с authmw. Это устраняет старый HTTP API, сохраняет компилируемость дерева после блока и позволяет компилятору выявить пропущенные вызовы. Wire-контракты защищаются контрактными и handler-тестами до/вместе с переносом; domain-тесты проверяют `ValidationError`, а mapper-тесты — статус/code/message/fields и unknown fallback.

## Risks / Trade-offs

- [Незаметное изменение JSON или заголовка при переносе DTO] → сохранить существующие типы/теги и добавить регрессионные тесты для `null`/`[]`, UTC, embedding, ETag и `Cache-Control`.
- [Пропущенный HTTP-caller после переноса middleware] → обновить server, handlers и прямые тестовые цепочки в одной последовательной задаче; проверить `go test` затронутых пакетов.
- [Неверное сопоставление domain error] → table-driven mapper-тесты на каждый известный sentinel и `ValidationError`; unknown fallback логируется caller.
- [Рост единого пакета ошибок] → ограничить каталог ошибками auth/users/groups ЛК; ошибки других модулей не переносить.
- [Existing WIP смешается с рефакторингом] → перед первым кодовым изменением сохранить baseline-patches/содержимое затрагиваемых файлов в `/tmp`; не коммитить чужие изменения без отдельной авторизации.

## Migration Plan

1. До реализации сохранить baseline затрагиваемых файлов в `/tmp` и сравнивать итоговые изменения с ним.
2. Выполнить задачи последовательно с тестами; перенос domain validation, HTTP-auth и всех его callers/tests делать одним компилируемым блоком, не редактируя generated code и миграции.
3. Запустить targeted tests, затем полный `CGO_ENABLED=1 go build ./... && go test ./... && go tool golangci-lint run`.
4. После review и code-simplifier создать archive OpenSpec; commit формировать только из файлов данного изменения поверх baseline. При невозможности безопасно отделить WIP остановиться до commit и сообщить об этом.
