# Design

## Context

- `models.PeriodName.Range(now)` считает в поясе процесса; `report_timezone` есть в конфиге с L5.3. Журнал `runs` — L7.1, снимок и `period` — L7.2, телеметрия — S2.6.
- Предпосылки: архивированы L7.1, L7.2. Перед apply сверить с кодом (`/opsx:update`).

## Decisions

### D1. Период
`period.Resolve(req *Period, report, now, loc) (Resolved{From, To, TZ, Preset}, error)`: preset — `time.Date` в `loc` (календарно); диапазон — разбор RFC 3339 с обязательным смещением (`Z` или `±hh:mm`), проверки. Вызывается при принятии (L7.2 сохраняет результат в снимке); для cron `now` = `scheduled_at`.

### D2. Проекции журнала
Два DTO как у отчётов (L4.1): `RunFull` и `RunViewer`. Фильтр видимости viewer: `author_id = $me AND kind in ('web','lk') AND <предикат доступа к отчёту>`; для editor/admin — `NOT (kind = 'preview' AND author_id <> $me)`. Ошибки — по коду из фиксированных шаблонов (как `NodeError`, S2.4).
