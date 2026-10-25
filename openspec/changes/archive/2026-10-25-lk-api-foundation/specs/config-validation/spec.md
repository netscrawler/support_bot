# Spec Delta

## ADDED Requirements

### Requirement: Секция личного кабинета
При `lk.enabled=true` конфиг MUST содержать `lk.public_origin` (абсолютный URL со схемой и хостом, без пути), а каждый элемент `lk.trusted_proxies` MUST быть корректным CIDR. Невалидные значения MUST NOT заменяться значениями по умолчанию. При `lk.enabled=false` секция не проверяется.

#### Scenario: ЛК без origin
- **WHEN** `lk.enabled: true`, а `lk.public_origin` пустой
- **THEN** бот не стартует с ошибкой про `lk.public_origin`

#### Scenario: Неверный CIDR
- **WHEN** `lk.trusted_proxies: ["10.0.0.0/33"]`
- **THEN** проверка падает с ошибкой про `lk.trusted_proxies`
