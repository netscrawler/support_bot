# Proposal

## Why

Ветка перехода на Chromium не собирается из-за несовместимых вызовов браузера и PDF-экспортера. Chromium нужен для печати HTML-отчётов с настройками страницы из CSS.

## What Changes

- Переключить экспорт HTML в PDF на headless Chromium с поддержкой `@page` и печати фона.
- Исправить API печати и скриншотов под установленную версию chromedp.
- Обновить оба контейнерных образа и описать зависимость для локального запуска и systemd.

## Capabilities

### New Capabilities

- `report-pdf-export` — формирование PDF из HTML-шаблона отчёта.

### Modified Capabilities

## Impact

Экспортеры отчётов, контекст генерации, Go-зависимости, оба Dockerfile и инструкции по запуску.
