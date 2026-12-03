# Map: Календарь звонков — путь к сдаче

## Destination

Готовый к сдаче сервис бронирования: контракт, типы встреч, доступность на 14 дней, создание и отмена встреч с защитой от конфликтов, админка, `/events`, API- и браузерные тесты, CI и публичный деплой.

## Notes

- **Tracker**: локальный markdown fallback, потому что `gh` не установлен/не авторизован. Канонический трекер остаётся GitHub по `docs/agents/issue-tracker.md`; карту можно перенести после `gh auth login`.
- Продуктовая спецификация: [spec.md](spec.md) — статус `ready-for-agent`.
- Читать перед работой: [`docs/specs/booking.md`](../../docs/specs/booking.md), [`docs/requirements.md`](../../docs/requirements.md), [`GLOSSARY.md`](../../GLOSSARY.md), [`docs/adr/`](../../docs/adr/).
- Стек: Go 1.22.12, Postgres 16, TypeSpec → OpenAPI 3.0 → `oapi-codegen`, Go-шаблоны + HTMX, Tailwind собирается в `web/static/app.css`, Docker.
- Время UTC; рабочие часы 09:00–18:00; шаг стартов 30 минут; окно 14 дней; конфликты запрещены между всеми типами.
- Этот заход включает исполнение первого tracer-bullet тикета (06), затем остальные implementation-тикеты. Открытые тикеты лежат в `issues/`.
- Для решений: `grilling` + `domain-modeling`; для исследований — `research`; для UI-проверок — `prototype`.

## Decisions so far

- [Scope and destination](issues/01-scope-and-destination.md): полный путь до сдачи; auth, мультихост, внешние календари, уведомления, reschedule и guest cancel — вне scope.
- [API shape and errors](issues/02-api-shape.md): `/api` с endpoint'ами типов, доступности, броней; UUID, RFC3339 UTC, `{ "error": "<code>" }`, коды 400/404/409/422/500.
- [Conflict strategy](issues/03-conflict-strategy.md): транзакция + глобальный `pg_advisory_xact_lock`, проверка только по `confirmed`, встык разрешено, второй конкурентный запрос — `409`.
- [Contract and UI](issues/04-contract-and-ui.md): TypeSpec — источник истины, OpenAPI 3.0, Go-типы через `oapi-codegen`, без TS SDK; серверный UI на Go-шаблонах + HTMX.
- [Testing boundaries](issues/05-testing-boundaries.md): unit для слотов/пересечений, API-интеграция к реальному серверу и Postgres, Playwright E2E к реальному серверу, без моков API.

## Not yet specified

- Детали деплоя: аккаунты Render/Neon, секреты, публичный URL, миграции на старте.
- Точный набор seed-данных и визуальные детали админки/страницы записи сверх референса.
- Способ запуска E2E в CI: compose-стек против service containers, кэш браузеров, артефакты.

## Out of scope

- Авторизация, личные кабинеты, несколько владельцев.
- Внешние календари, email/SMS/telegram-уведомления.
- Перенос встречи, отмена гостем, выбор таймзоны гостем.
- Редактирование типа встречи после создания, пагинация, аудит.
