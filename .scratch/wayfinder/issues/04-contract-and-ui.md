# Contract and UI

Type: grilling
Status: resolved
Blocked by: 02
Spec: ../../../docs/specs/booking.md §7.4

## Question

Как связаны контракт, генерация и интерфейс?

## Answer

TypeSpec — источник истины. Из него генерируется OpenAPI 3.0, из OpenAPI — Go-типы через `oapi-codegen` и TypeScript SDK через `@hey-api/openapi-ts`; SDK бандлится в `web/static/sdk.js` и используется формой бронирования. Одна команда `make generate`; сгенерированные файлы не правятся руками, CI проверяет отсутствие diff. UI — Go-шаблоны + HTMX; Tailwind собирается в `web/static/app.css`, HTMX лежит в `web/static/htmx.min.js`. Решения: `docs/adr/0001-go-server-rendered-htmx.md`, `docs/adr/0004-typespec-and-client-sdk.md`.
