# Design

## Context

- Квота `view` в очереди и пропуск — L7.1; исполнитель с целевым узлом и html-только — S5.1; `WriteDashboard` — E5.2; параметры — S3.1.
- Предпосылки: архивированы E5.2 и SYS-3. Перед apply сверить с кодом (`/opsx:update`).

## Decisions

### D1. Ключ набора и кеш
`live_key = sha256(report_id, revision, node_id, канонический период, канонические параметры)`. `live_results(live_key pk, run_id, html_path, script_hashes, click_map, state, created_at, expires_at)`. Попадание: `state=succeeded and created_at > now() - ttl`. Склейка: вставка `live_results` со `state=running` и `run_id` в той же транзакции, что `Enqueue`; конкурентная вставка того же ключа (`ON CONFLICT DO NOTHING`) → вернуть существующий `run_id` (202).

### D2. Отмена предыдущего view
Частичный уникальный индекс `runs(author_id) where kind='view' and state in ('queued','running')` не подходит (новый должен отменять старый): при постановке в транзакции — `UPDATE runs SET state='cancelled' WHERE author_id=$me AND kind='view' AND state='queued'`; `running` отменяется через контекст воркера. Склеенный запуск другого зрителя не отменяется: отменяются только запуски с `author_id = $me`.

### D3. Исполнение
`pipeline.Run` с целью «html узла N, но предки всех `snk.report`»: нужное множество — предки всех выходов, рендер — только N в формате html. Evaluation — как у боевого запуска.

### D4. Очистка
Раз в 10 минут удаляются `live_results` с `expires_at = created_at + ttl + 1h` в прошлом и их файлы.
