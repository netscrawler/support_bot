# Design

## Context

- Артефакты движка — в памяти (`export.Render`); `run.workdir` для DuckDB — S2.3; запуски — L7.1–L7.3.
- Предпосылки: архивированы L7.1–L7.3. Перед apply сверить с кодом (`/opsx:update`).

## Decisions

### D1. Раскладка на диске
`storage.path/artifacts/<run_id>/<artifact_id>` и `storage.path/tmp/<run_id>/…`; публикация — запись во `tmp`, `fsync`, `rename` в `artifacts`, затем вставка метаданных в БД. Рабочий каталог запуска — `storage.path/work/<run_id>` (DuckDB `temp_directory`), удаляется по завершении.

### D2. Квота
`storage_usage(id=1, used_bytes)` и резервирование `UPDATE storage_usage SET used_bytes = used_bytes + $n WHERE used_bytes + $n <= $limit RETURNING` до записи файла; освобождение при очистке. Лимит результата запуска — сумма размеров до записи. Рабочий каталог — проверка размера `du` раз в секунду фоновой горутиной запуска; превышение — отмена контекста с причиной `workspace_limit_exceeded`.

### D3. Очистка
Раз в час: метаданные с `expires_at < now()` удаляются, файлы — следом, квота уменьшается. При старте: `tmp` и `work` целиком, файлы в `artifacts` без метаданных. Скачивание проверяет срок по метаданным, а не по наличию файла.

### D4. Конфиг
`storage.path` (обязателен при `lk.enabled`), `storage.max_bytes` (10 GiB), `run.max_result_bytes` (100 MiB), `run.workspace_max_bytes` (1 GiB), `retention.artifacts` (24h), `retention.runs` (365d) в `config.example.yaml`.
