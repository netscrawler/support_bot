# Design

## Context

- Реестр и схема — E1.1. В `exportV2:internal/evaluator/rows.go` есть `RowEngine` (CEL над строками с `row`, `value`, `rows`), его использует `condfmt`. В master `internal/evaluator` — CEL для evaluation и params.
- Предпосылка: архивирован E1.1. Перед apply сверить с кодом (`/opsx:update`).

## Decisions

### D1. Порядок проверки
Сначала схема (структурные ошибки, JSON Pointer от валидатора схемы). Если структура невалидна — возвращаются только её ошибки: контекстные проверки на сломанной структуре дают шум. Затем контекстные проверки обходом модели.

### D2. CEL-окружения
`internal/export/expr` с тремя окружениями: `RuleEnv` (`row`, `value`, `rows` как `map`/`dyn`), `SubstEnv` (таблицы входов как `list(map(string,dyn))` по именам, `period_from`, `period_to` — timestamp, `params` — `map(string,dyn)`, `report` и `run` — объекты), `URLEnv` (`row`). Имена таблиц с кириллицей и пробелами недопустимы как идентификаторы CEL, поэтому таблицы доступны ещё и как `tables["Имя"]`; прямое имя — только для имён-идентификаторов. Подстановки `${…}` выделяются парсером с учётом вложенных скобок и строк.

### D3. Ошибки
`FieldError{Path, Code, Message}` с кодами `schema`, `duplicate_id`, `unknown_table`, `cel_compile`, `format_empty`. Тот же тип возвращает валидатор DSL (S2.1) — определяется здесь и экспортируется.

## Risks / Trade-offs

- [`tables["Имя"]` менее удобен] → обычные имена работают напрямую; редактор подсказывает форму из каталога.
