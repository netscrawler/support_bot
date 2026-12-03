# Design

## Context

- Рендер html возвращает `ScriptHashes` (E1.5–E1.6); разрешённый документ знает блоки с `on_click` и показанные строки (E1.4); итог запуска считает L7.5; квота — L7.4.
- Предпосылки: архивированы ЛК-7, S5.1. Перед apply сверить с кодом (`/opsx:update`).

## Decisions

### D1. Хранение
`dashboard_versions(report_id, node_id, run_id pk, created_at, period jsonb, params jsonb, html_path, size_bytes, script_hashes text[], click_map jsonb, defaults bool)`. Html — файл в `storage.path/dashboards/<report_id>/<node_id>/<run_id>.html` (атомарная запись как у артефактов), учёт в `storage_usage`. `defaults` — версия построена на значениях по умолчанию (все параметры из `default` и период = `default_period`); нужен публичной ссылке (E5.2).

### D2. Карта кликов
`click_map` = `{block_id: [{row_index: {field: value}}]}` только для полей, используемых действием `on_click` блока; для `url` — уже вычисленный URL. Строится в `document` (E1.4) вместе с html.

### D3. Срок
После создания версии в той же транзакции: удалить версии пары старше `history.days` и сверх `history.max_versions` (по `created_at desc`), файлы — после коммита. Ежедневная очистка — та же функция по всем парам (на случай уменьшения `history`).

### D4. Схема
`history: {days: 1..3650, max_versions: 1..10000}` добавляется в схему DSL v2 (S2.1) с умолчаниями.
