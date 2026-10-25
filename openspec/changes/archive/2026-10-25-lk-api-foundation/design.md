# Design

## Context

- HTTP-сервер — `internal/api/http/server.go` на `httplib.Router` (обёртка над `http.ServeMux` с цепочкой middleware: recover, metrics, trace, gzip, log). Сейчас там один маршрут `/api/v1/public/report/{report_id}`.
- `httplib.HTTPError{Code,Message}` и `httplib.Decode[T]` (лимит тела) — общие помощники. `middlewares.Trace` уже кладёт trace id в контекст.
- Требования — `docs/lk/requirements.md` §12, §22.1, LK-OPS-03/07. Предпосылок нет: изменение первое в плане.

## Goals / Non-Goals

**Goals:** контракт, на который опираются все следующие изменения ЛК; контрактный тест OpenAPI, который ловит рассинхрон с первого маршрута.

**Non-Goals:** аутентификация и права (L1.3–L1.6), бизнес-маршруты, генерация кода из OpenAPI.

## Decisions

### D1. Ошибка — расширение `httplib.HTTPError`
Добавить в `HTTPError` поля `Error string` (`json:"error"`), `RequestID string` (`json:"request_id"`), `Fields []FieldError` (`json:"fields,omitempty"`). `Write(w)` → `WriteCtx(w, r)` берёт request_id из контекста. Существующие переменные `ErrNotFound` и т. п. получают коды (`not_found`, `forbidden`…). Отдельный тип ошибки для ЛК отвергнут: публичный API обязан иметь тот же формат (LK-API-08).

### D2. Request ID
Новый middleware `RequestID` первым в цепочке: валидный входной `X-Request-ID` (`[A-Za-z0-9._-]{1,128}`) или UUIDv4; кладёт в контекст и ответ. Логгер запроса и `Trace` берут его оттуда. Уже имеющийся trace id не заменяется: request_id — внешний идентификатор для клиента.

### D3. Строгий декодер
Поправка при реализации (решение пользователя): вместо ручного прохода по токенам — `encoding/json/v2` (в Go 1.27 доступен без GOEXPERIMENT). Он сам отклоняет дубли ключей на любой глубине, невалидный UTF-8 и хвост после значения; неизвестные поля — `json.RejectUnknownMembers(true)`. Имена полей v2 сравнивает с учётом регистра, поэтому `{"name":..,"NAME":..}` даёт `unknown_field`, а не тихую перезапись. Ниже — исходный вариант.

`httplib.Decode` дополняется: проверка Content-Type (415), `DisallowUnknownFields`, поиск дубликатов ключей отдельным проходом `json.Decoder.Token()` (стандартный декодер дубли молча перезаписывает), `http.MaxBytesReader` → 413. Альтернатива (сторонний строгий парсер) отклонена: не нужна новая зависимость ради одной проверки.

### D4. Пагинация
`httplib.Page{Limit,Offset}` + `ParsePage(r, allowedFilters...)`: проверяет limit/offset и отклоняет неизвестные query-параметры. Ответ `httplib.List[T]{Items []T; Total int}`.

### D5. Группы маршрутов и `lk.enabled`
В `Server` три группы: `/api/v1/public`, `/api/v1/auth`, `/api/v1/lk`. Группы auth/lk регистрируются, только если `lk.enabled`; иначе на их префиксы — обработчик 404 в новом формате. `NoStore`-middleware навешивается на группы auth/lk. Сервер получает `*lk.Config` новым аргументом конструктора.

### D6. OpenAPI и контрактный тест
`docs/lk/openapi.yaml` встраивается через `embed` и отдаётся как `application/yaml`. Поправка при реализации: `go:embed` не видит файлы выше каталога пакета, поэтому embed делает крошечный пакет `docs/lk` (`openapi.go` рядом с YAML), а не `internal/api/http/openapi`; путь документа из LK-API-04 сохраняется. `httplib.Router` дополняется списком зарегистрированных `(method, pattern)`. Тест строит сервер со всеми группами и сравнивает этот список с `paths` OpenAPI (YAML разбирается `gopkg.in/yaml.v3`, уже в go.mod через cleanenv; проверить при реализации). Маршруты `/healthz`, `/metrics`, `/api/v1/openapi.yaml` в исключениях.

### D7. Конфиг
`internal/config`: секция `lk` — `enabled`, `public_origin`, `trusted_proxies []string`, `cookie_secure` (по умолчанию `true`). `Config.Validate` проверяет по спеке. Тип — `lk.Config` в новом пакете `internal/lk` (сюда же лягут следующие настройки ЛК).

### D8. Непопавшие в маршрут запросы и логи (уточнено при реализации)
- Mux отдаёт свой 404 мимо middleware, поэтому на префиксы `/api/v1/auth/` и `/api/v1/lk/` регистрируются catch-all обработчики через цепочку группы (и при включённом, и при выключенном ЛК): так 404 получает новый формат, `X-Request-ID` и `no-store`. Catch-all исключены из контрактного теста.
- `RequestID` стоит перед `RecoverMiddleware`, чтобы и 500 после паники нёс request_id.
- `LogRequest` не пишет тело запроса для auth/lk: там будут пароли и токены (LK-SEC-03). Остальные настройки `lk.*` (LDAP, очередь, хранилище) добавляют их изменения.

## Risks / Trade-offs

- [Изменение тела ошибки публичного API] → коды не меняются, добавляются поля; клиенты, читающие `message`, не ломаются.
- [Контрактный тест мешает добавлять маршрут без OpenAPI] → это и есть цель (LK-API-12): OpenAPI пишется до обработчика.
