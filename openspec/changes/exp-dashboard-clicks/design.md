# Design

## Context

- Схема `on_click` — E1.1; карта кликов — E5.1 (версии) и E6.1 (`live_results.click_map`); `init.js` и CSP-хеши — E1.6; доступ к отчётам — L4.1.
- Предпосылки: архивированы E6.1, E6.2. Перед apply сверить с кодом (`/opsx:update`).

## Decisions

### D1. Скрипт
`init.js` вешает обработчики: ECharts `chart.on('click', p => post(blockId, p.dataIndex))`, строки таблиц — делегирование по `tr[data-row-index]` внутри блоков с `data-on-click`. `window.parent.postMessage({type:'on_click', block_id, row_index}, '*')` — целевой origin неизвестен html (iframe без `allow-same-origin` имеет opaque origin), поэтому проверку источника делает ЛК: `event.source === iframe.contentWindow`.

### D2. Сервер
`click` находит результат по `run_id`: запуск `view` (`live_results`) того же отчёта и `node_id` или версию (`dashboard_versions`); проверяет доступ к отчёту; берёт `on_click` блока из layout снимка запуска, значения — из `click_map[block_id][row_index]`. Ответ: `{action:"filter", params:{...}}`, `{action:"open_report", report_id, params}` (после проверки доступа к цели) или `{action:"url", url}`.

### D3. Pdf
Для печати (pdf/png) рендер ставит `<a href>` в ячейках строк таблиц с `url`. Для графиков `paginate.js` после отрисовки накладывает поверх каждой точки прозрачный абсолютно позиционированный `<a href>` по координатам `chart.convertToPixel`; chromium сохраняет такие ссылки в pdf. Так требование «ссылка ячейки или точки» выполняется для обоих блоков без изменения вида.

## Risks / Trade-offs

- [`postMessage` с `*`] → сообщение не содержит секретов и действий; сервер всё решает сам.
- [Наложенные ссылки сместятся при другой ширине] → накладываются после пагинации, в той же вкладке, что печать.
