# Tracer bullet: список типов встреч

Type: task
Status: open
Blocked by: —
Spec: ../../../docs/specs/booking.md §3.1, §5.1, §6, §7.4

## Outcome

Провести одну небольшую функцию через весь стек: показать активные типы встреч на главной.

1. **Контракт**: добавить `EventType` и `GET /api/event-types` в TypeSpec; собрать OpenAPI 3.0.
2. **Генерация**: `oapi-codegen` → Go-типы в `internal/api`; `make generate` без ручных правок.
3. **Сервер**: `store.ListActiveEventTypes`, handler `GET /api/event-types`, seed одного демо-типа командой `make seed`.
4. **Интерфейс**: главная страница рендерит активные типы из БД, каждый ведёт на `/book/{id}`.
5. **Тесты**: API-интеграционный тест на `GET /api/event-types`; тест, что главная показывает seeded-тип; проверка `make generate` без diff.

## Acceptance criteria

- `mise run check` зелёный.
- `make generate` не оставляет diff.
- `GET /api/event-types` возвращает seeded-тип.
- На `/` виден тип и ссылка на `/book/{id}`.
- Сгенерированные файлы помечены `DO NOT EDIT`.

## Notes

Это первый вертикальный срез, а не полная реализация типов. Создание/архивация — в следующем тикете.
