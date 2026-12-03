# Design

## Context

- excelize v2.11 `AddChart` поддерживает `Line`, `Area`/`AreaStacked`, `Bar`/`Col` со stacked-вариантами, `Scatter`, `Bubble`, `Pie`, `Doughnut`, `Radar` и комбинирование (`AddChart(sheet, cell, chart, combo...)`) с `SecondPlotValues`. Нативных funnel/treemap/sankey (chartex) в excelize нет — ТЗ выносит их в картинки.
- Раскладка листа — E2.1 (48 колонок, высоты графиков `s|m|l`). Браузер и `Render` — E1.7.
- Предпосылки: архивированы EXP-1, E2.1. Перед apply сверить с кодом (`/opsx:update`).

## Decisions

### D1. Соответствие видов
`ChartDef.Native` (E1.1) выбирает ветку. Отображение: `line`→Line, `area`→Area/AreaStacked, `bar` (`horizontal`)→Bar/Col (+Stacked), `combo`→первая серия-вид + `combo` вторым графиком с `Y2`, `scatter`→Scatter, `bubble`→Bubble, `pie`→Pie, `doughnut`→Doughnut, `radar`→Radar. Цвета серий — `Fill.Color` из палитры, формат оси — `NumFmt.CustomNumFmt` из `ExcelNumFmt` (E1.3), легенда — `Legend.Position`.

### D2. Размер
Диаграмма якорится на верхнюю левую ячейку блока, `Dimension{Width, Height}` в пикселях = сумма ширин колонок блока и высот строк графика (E2.1). Так пропорции равны html.

### D3. Картинки
`Render` при наличии `xlsx` и ненативных графиков использует вкладку chromium из E1.7: после пагинации (или на ленте, если pdf/png не выбраны) — `CaptureScreenshot` с `clip` по `data-block-id` и `deviceScaleFactor:2`. Байты передаются xlsx-рендеру картой `blockID → png`, `AddPictureFromBytes` с размером блока. Если chromium недоступен, формат `xlsx` падает с `render_failed`, а не выводит книгу без графика (EXP-ERR-01).

## Risks / Trade-offs

- [Вид в Excel отличается сглаживанием и сеткой] → это допустимые отличия EXP-XLS-03; проверка E08 сравнивает только перечисленные свойства.
