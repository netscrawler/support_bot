# Design

## Context

- `internal/runlog` пишет итог запуска и через `alerter.go` шлёт уведомление о сбое по `alerts.chat_id` или учёткам admin (L3.2), с логикой «без повторов до восстановления».
- Получатели и доставка по каналам — существующие (`internal/delivery`), граф зависимостей — `internal/deps` (L5.1). Статус `interrupted` появится с L7.1; до этого событие просто не возникает.
- Предпосылки: архивирован ЛК-5. Перед apply сверить с кодом (`/opsx:update`).

## Decisions

### D1. Хранение
`alert_rules(id, name unique, enabled, scope_kind, scope_ids uuid[], events text[], recipient_id fk restrict, cooldown_minutes, revision, ...)` и `alert_state(rule_id, report_id, event, last_sent_at)` для cooldown, `report_last_outcome(report_id, outcome)` для `recovered`. `fk restrict` на получателя — защита на уровне БД вдобавок к `resource_in_use`.

### D2. Обработка
После фиксации итога боевого запуска `alert.Process(ctx, run)`: событие по итогу (и `recovered` по прошлому итогу), выбор включённых правил по охвату (группы — через `report_access_groups`), cooldown по `alert_state` в транзакции (`SELECT ... FOR UPDATE`), отправка асинхронно с таймаутом 30 секунд. Совпало ли хотя бы одно правило — возвращается вызывающему для запасного пути (SYS-ALR-04).

### D3. Метрики
`sbot_alerts_sent_total{event}`, `sbot_alerts_suppressed_total{event}`, `sbot_alerts_failed_total{event}` — без меток отчёта.

### D4. Запасной путь и `partial`
SYS-ALR-04 называет для запасного пути события `failed|interrupted`, а нынешнее поведение уведомляет и о `partial`. Решение агента: запасной путь покрывает `failed`, `partial` и `interrupted` — нынешнее поведение сохраняется и дополняется `interrupted`; правила алертов ничего не теряют. Пользователь может сузить до `failed|interrupted` правкой одного условия.

## Risks / Trade-offs

- [Запасной путь и правила дублируют логику «без повторов»] → запасной путь сохраняет нынешнее поведение без изменений, правила — свою логику cooldown.
