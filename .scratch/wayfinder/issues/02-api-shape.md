# API shape and errors

Type: grilling
Status: resolved
Blocked by: 01
Spec: ../../../docs/specs/booking.md §5

## Question

Какие пути, методы, поля и коды ответов фиксируем для API?

## Answer

База — `/api`. Идентификаторы — UUID, время — RFC3339 UTC.

- `GET /api/event-types` — активные типы; `?includeArchived=true` для админки.
- `POST /api/event-types` — создать тип, `201`.
- `DELETE /api/event-types/{id}` — архивировать, `204`.
- `GET /api/event-types/{id}/availability` — 14 дней, слоты и `freeCount`.
- `POST /api/bookings` — создать встречу, `201`.
- `GET /api/bookings` — предстоящие подтверждённые, сортировка по началу.
- `DELETE /api/bookings/{id}` — отменить, `204`.
- `GET /healthz` — `200`/`503`.

Ошибки: `{ "error": "<code>" }`, коды `400 invalid_json`, `404 not_found`, `409 slot_taken`, `422 validation_failed`, `500 internal`.
