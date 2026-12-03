# Design

## Context

- `exportV2:assets/embed.go` встраивает `chart.umd.min.js`; `internal/exporter/html/chart*.go` строят конфиг Chart.js. Заменяется на ECharts.
- `ChartView` из E1.4 уже содержит серии, категории, тип оси и цвета.
- Предпосылки: архивированы E1.1–E1.5. Перед apply сверить с кодом (`/opsx:update`).

## Decisions

### D1. ECharts как файл в репозитории
`assets/js/echarts.min.js` версии 5.6.0 (полная сборка: в ней есть sankey, treemap, gauge, radar), встраивается `embed` и выводится внутри `<script>` один раз на документ. CDN недопустим (EXP-DSH-08: внешних запросов нет).

### D2. Опции строит Go
`chartOption(ChartView) map[string]any` — для каждого вида своя функция, зарегистрированная в реестре вида (EXP-REG-02), а не `switch` в рендере. Результат — JSON в `<script type="application/json">` (D1 из E1.5). Рендерер SVG (`renderer:'svg'`): векторная печать в pdf и стабильная растеризация в png.

### D3. Скрипт инициализации
Один статичный скрипт `assets/js/init.js`: находит блоки графиков, читает JSON, подставляет форматтеры по полю `fmt` (описание `format.Spec`), вызывает `echarts.init(el,{renderer:'svg'}).setOption(opt)` с `animation:false`, по готовности всех графиков ставит `document.body.dataset.chartsReady="1"` (сигнал для chromium в E1.7). Форматтер чисел на JS реализует то же подмножество кодов, что `FormatValue` (E1.3); совпадение проверяется в E1.7 сравнением вывода скрипта в chromium с Go на общем наборе значений.

### D4. Хеши
Хеш `echarts.min.js` и `init.js` вычисляется один раз при старте процесса (содержимое фиксировано) и добавляется в `ScriptHashes`.

## Risks / Trade-offs

- [Размер html растёт примерно на 1 МБ] → один раз на документ; html хранится в версиях дашборда и учитывается в квоте (EXP-DSH-05).
- [JS-форматтер может разойтись с Go] → общий тест в chromium (E1.7) на том же наборе, что E04.
