# Proposal

## Why

Запуски из ЛК должны поддерживать произвольный диапазон дат и одинаково считать периоды в часовом поясе отчётов, а пользователям нужен журнал: editor и admin — полный с телеметрией, viewer — только свои запуски без внутренней диагностики. Этап ЛК-7, изменение L7.3.

## What Changes

- Период: `{preset: today|yesterday|week|month}` или `{from, to}` в RFC 3339 с явным смещением, не вместе; границы календарные в `report_timezone`, диапазон `[from,to)`; пользовательский диапазон не больше 366 суток, `from < to`; без `period` — `default_period` (по умолчанию `today`); для отчёта с `uses_period: false` передача периода — 422, `period = null`; период вычисляется один раз при принятии, для cron — от запланированного времени; API возвращает фактические `from`, `to`, `timezone`, `preset` (LK-JOB-13, LK-JOB-14).
- `GET /lk/runs` и `GET /lk/runs/{id}` (LK-RUN-05, LK-JOB-03, LK-JOB-04):
  - editor и admin — полный журнал с фильтрами `report_id`, `actor_id`, `type`, `state`, `from`, `to` и пагинацией; запись — версии, этапы, телеметрия узлов, статусы доставки по выходам и адресам без секретов; чужие запуски `preview` не видны;
  - viewer — только свои запуски по доступным ему сейчас отчётам, упрощённо `{id, report_id, report_title, mode, state, created_at, started_at, finished_at, period, artifacts, error, skip_reason}`; после понижения запуски `test`/`manual` недоступны (404); чужой — 404;
  - ошибки — безопасные `code`/`message` и `request_id`, без SQL, тел ответов источников, путей, адресов получателей, кода и стека; доступ перепроверяется при каждом чтении.

Требования: LK-RUN-05, LK-JOB-03..04, LK-JOB-13..14. Приёмка: A25 в части периодов (границы месяца и пояса, очередь через полночь, `default_period`, диапазон > 366 суток, `from ≥ to`, вместе с preset); backup и restore — L9.3.

## Capabilities

### New Capabilities
- `run-journal-api`: журнал запусков в ЛК по ролям и выбор периода запуска.

### Modified Capabilities
- `report-period`: периоды считаются календарно в `report_timezone`; добавляется произвольный диапазон.

## Impact

- Код: `models.PeriodName.Range` → расчёт в `report_timezone`, разбор `{from,to}`; обработчики `lk/runs` и OpenAPI; проекции журнала по ролям.
- Предпосылки: L7.1, L7.2 в архиве.
