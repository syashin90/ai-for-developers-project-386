# 15: Генерируемый клиентский SDK

**What to build:** TypeSpec, OpenAPI, Go-типы и клиентский SDK генерируются одной командой; браузерная форма бронирования вызывает API через сгенерированный SDK.

**Blocked by:** 09 — Создание встречи и конфликты

**Status:** resolved

- [x] `mise run generate` собирает TypeSpec → OpenAPI → Go-типы и `net/http`-маршруты → TypeScript SDK → браузерный бандл.
- [x] Сервер регистрирует API-маршруты через сгенерированный `api.HandlerFromMux`; ручной список маршрутов удалён.
- [x] SDK генерируется из OpenAPI, а не пишется руками; бандл подключается на странице записи.
- [x] Форма бронирования вызывает `POST /api/bookings` через SDK; есть server fallback без JS.
- [x] E2E проверяет, что SDK загружен и что конфликт показывается через SDK-путь.
- [x] Генерируемые пути и запрет ручных правок записаны в `AGENTS.md`.
- [x] `mise run check` зелёный.

## Answer

Добавлены `@hey-api/openapi-ts`, `@hey-api/client-fetch`, `esbuild` и TypeScript 5.9.3. `make generate` теперь выполняет TypeSpec → OpenAPI 3.0 → Go-типы + `net/http`-маршруты (`std-http-server`) + TS SDK в `web/sdk` → бандл `web/static/sdk.js` через esbuild. `internal/server` реализует сгенерированный `api.ServerInterface`, а `Handler()` регистрирует API через `api.HandlerFromMux`; ручные `mux.HandleFunc` для `/api/...` удалены. `web/sdk-entry.ts` настраивает baseUrl на текущий origin. `web/static/booking.js` использует `CalendarApi.bookingsCreate`; форма помечена `data-booking-form` и `hx-boost="false"`, чтобы HTMX не перехватывал submit. Server-side форма остаётся fallback. E2E проверяет `window.CalendarApi` и inline-ошибку конфликта.

## Commits

- [`246c04c`](https://github.com/syashin90/ai-for-developers-project-386/commit/246c04c) — `feat(sdk): generate client and use it for booking`.
- [`ee4c71a`](https://github.com/syashin90/ai-for-developers-project-386/commit/ee4c71a) — `build(api): generate net/http routes from contract`.
