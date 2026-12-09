# 06: Tracer bullet: список типов встреч

Spec: #1

**What to build:** Гость открывает главную и видит активные типы встреч из базы; каждый тип ведёт на страницу записи. Список на главной остаётся серверным рендерингом. Чтобы этот же тикет показывал всю контрактную цепочку, в нём зафиксирован один небольшой сквозной SDK-сценарий — форма записи.

**Blocked by:** None (can start immediately)

**Status:** resolved

- [x] В контракте описан тип встречи и операция списка активных типов, включая `includeArchived`.
- [x] Из контракта генерируются Go-типы; повторная генерация не даёт diff.
- [x] API-маршруты регистрируются через сгенерированный `api.HandlerFromMux`, а не вручную.
- [x] Демо-тип создаётся отдельной seed-командой и не дублируется при повторном запуске.
- [x] `GET /api/event-types` возвращает активные типы; архивные — только с `includeArchived=true`.
- [x] В контракте `200` — всегда массив; сбой БД описан отдельными ответами `500 internal` и `503 unavailable`.
- [x] Главная показывает активные типы и ведёт на `/book/{id}`.
- [x] Локально на реальном сервере и Postgres: главная показывает seeded-тип, API возвращает его; результат можно увидеть без дополнительных тикетов.
- [x] API-тест и тест главной покрывают пустой и непустой список.
- [x] `mise run check` зелёный.

## Small end-to-end SDK scenario

1. **TypeSpec**: `BookingCreate` и `POST /api/bookings`.
2. **Генерация**: `mise run generate` собирает OpenAPI 3.0, Go-типы, `net/http`-маршруты, TypeScript SDK в `web/sdk` и браузерный бандл `web/static/sdk.js`.
3. **Интерфейс**: `web/static/booking.js` вызывает `CalendarApi.bookingsCreate` из формы записи; ручных `fetch` для бронирования нет.
4. **Сервер**: живой сервер отвечает `201` для свободного слота и `409 slot_taken` для занятого; интерфейс показывает понятное сообщение.
5. **Проверка**: Go API-интеграция проверяет `201/409` на реальном Postgres; Playwright E2E проверяет SDK-вызов, подтверждение и конфликт на настоящем сервере.

## Answer

Реализовано на `main`:

- TypeSpec-контракт `EventType` и `GET /api/event-types`; OpenAPI 3.0, Go-типы, `net/http`-маршруты, TS SDK и бандл сгенерированы и закоммичены. Для списка `200` — массив, `500`/`503` — отдельные ответы с `Error`.
- Postgres-store отдаёт активные/архивные типы; время приводится к UTC.
- Seed-команда идемпотентно создаёт демо-тип «30-минутный звонок».
- Главная рендерит активные типы и ведёт на `/book/{id}`.
- Сквозной SDK-сценарий: `POST /api/bookings` вызывается из формы через `CalendarApi.bookingsCreate`; `201`/`409` проверены API-тестами и Playwright E2E.
- Публичная проверка: https://calendar-qm49.onrender.com — запись создаётся, видна владельцу, повторная/пересекающаяся отклоняется.

## GitHub dependencies

None (can start immediately).

## Commits

- [`0a19cb0`](https://github.com/syashin90/ai-for-developers-project-386/commit/0a19cb0) — `feat(api): list event types end-to-end`.
- [`ee4c71a`](https://github.com/syashin90/ai-for-developers-project-386/commit/ee4c71a) — `build(api): generate net/http routes from contract`.
