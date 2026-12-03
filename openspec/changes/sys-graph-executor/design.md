# Design

## Context

- `internal/processor/duck.DB`: `New()` открывает DuckDB в памяти, `LoadDataFromMapSlice` создаёт таблицы из `[]map[string]any`, `ExecuteQuery` возвращает `[]map[string]any`. `SQLRunner` на каждый шаг открывает новый DB и грузит весь датасет.
- `collector.Collector.Collect(ctx, cards...)` параллельно собирает карточки с лимитом `collectorsParallel=30`, коллекторы реализуют `Fetch(ctx, card)`.
- Провайдер подключений с ревизиями — S1.1; модель v2 и реестр — S2.1; хранение — S2.2. Лимит и прерывание рабочего каталога — L7.4/L7.6.
- Предпосылки: архивированы S2.1, S2.2. Перед apply сверить с кодом (`/opsx:update`).

## Goals / Non-Goals

**Goals:** исполнитель графа, источники и `xf.sql` на одном DuckDB, типы.

**Non-Goals:** `xf.lua`, `qa.assert`, коды ошибок узлов (S2.4), `snk.report`, evaluation и dedup (S2.5), телеметрия (S2.6).

## Decisions

### D1. Исполнитель
`pipeline.Run(ctx, snap Snapshot) (*Result, error)`: `Snapshot{DSL, Connections map[name]connection.Snapshot, Scripts, Period, Params}` — всё, что нужно запуску, в памяти. Алгоритм: обратный обход от выходов и `qa.assert` → множество нужных узлов (остальные `pruned`); источники из нужных — в `errgroup` с семафором; остальные — цикл «первый готовый в порядке `nodes`». Узел реализует `component.Executor{Exec(ctx, rc *RunCtx, inputs map[string]*table.Table) (map[string]*table.Table, error)}`; реестр S2.1 связывает имя компонента с исполнителем.

### D2. DuckDB
`duck.Session` на запуск: `sql.Open("duckdb", "")` + `SET temp_directory='<workdir>/duck'`, `SET memory_limit`, `SET threads` из конфига (`duckdb.memory_limit` по умолчанию — нынешнее значение DuckDB по умолчанию, `duckdb.threads` — число CPU). Регистрация таблицы источника — лениво при первом SQL-узле, которому она нужна (`registered map[name]bool`), через `Appender` с типами колонок. `xf.sql` выполняется как `CREATE TABLE "<output>" AS <sql>`, затем типы из `DESCRIBE` и строки из `SELECT *` в `table.Table`. DuckDB не скрывает таблицы без отдельных схем, поэтому SQL-узел технически видит все материализованные таблицы запуска. Ограничение «видит только входы» обеспечивается статически валидатором графа (S2.1) и не исполняется — SQL сервер не разбирает (SYS-DSL-05). Конфликт имён решается тем, что `output` уникальны среди входов узла.

### D3. Источники
Коллекторы получают `SourceRequest{Connection connection.Snapshot, Query, Params map[string]string, Options, Secret, CardUUID}` вместо `models.Card`; `params` с `=` вычисляются существующим `evaluator.EvalStr` с периодом. Результат коллектора — `table.Table`: коллекторы, которые сейчас отдают `[]map[string]any`, получают помощник `table.FromMaps(rows, nativeOrder []string)` с порядком первого появления, а там, где источник знает порядок (pg, CSV/XLSX у http, поля JSON), передают его явно.

### D4. Ошибки
Ошибка источника → `NodeError{NodeID, Code:"source_failed", Message: безопасный текст}` и остановка запуска (контекст отменяется для остальных источников).

## Risks / Trade-offs

- [SQL-узел видит все материализованные таблицы, а не только входы] → осознанно (SYS-DSL-05); граф гарантирует отсутствие конфликтов имён.
- [Перевод всех коллекторов на таблицы] → механический, по коллектору за задачу.
