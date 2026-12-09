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
- Исполнение разбито через `/to-tickets`: тикеты 06–14, статус `ready-for-agent`. 06 — tracer bullet с рабочим результатом; 07 и 08 параллельны после 06; 13 — CI checks, 14 — release-please; 11 и 12 — финальные.
- Handoff для `/implement-spec`: [spec.md](spec.md) + тикеты `issues/06–14`.
- Для решений: `grilling` + `domain-modeling`; для исследований — `research`; для UI-проверок — `prototype`.

## Decisions so far

- [Scope and destination](issues/01-scope-and-destination.md): полный путь до сдачи; auth, мультихост, внешние календари, уведомления, reschedule и guest cancel — вне scope.
- [API shape and errors](issues/02-api-shape.md): `/api` с endpoint'ами типов, доступности, броней; UUID, RFC3339 UTC, `{ "error": "<code>" }`, коды 400/404/409/422/500.
- [Conflict strategy](issues/03-conflict-strategy.md): транзакция + глобальный `pg_advisory_xact_lock`, проверка только по `confirmed`, встык разрешено, второй конкурентный запрос — `409`.
- [Contract and UI](issues/04-contract-and-ui.md): TypeSpec — источник истины, OpenAPI 3.0, Go-типы и `net/http`-маршруты через `oapi-codegen`, TypeScript SDK для формы бронирования; серверный UI на Go-шаблонах + HTMX.
- [Testing boundaries](issues/05-testing-boundaries.md): unit для слотов/пересечений, API-интеграция к реальному серверу и Postgres, Playwright E2E к реальному серверу, без моков API.
- [06 Tracer bullet: список типов встреч](issues/06-tracer-bullet-event-types.md): контракт → генерация → store → главная; API и UI покрыты тестами, ручная проверка на реальном Postgres.
- [07 Создание и архивация типов](issues/07-create-event-type.md): `POST/DELETE`, валидация, `/admin`, архив скрывает тип без удаления истории.
- [08 Доступность и страница записи](issues/08-availability-and-booking-page.md): 14 дней UTC, сетка 09:00–18:00 с шагом 30 минут, занятые слоты, `/book/{id}`.
- [09 Создание встречи и конфликты](issues/09-create-booking.md): `POST /api/bookings`, advisory lock, `409` при занятом слоте, `422` при невалидных данных.
- [10 Предстоящие встречи и отмена](issues/10-events-and-cancel.md): `GET /api/bookings`, `DELETE` отмены, `/events`, освобождение слота.
- [11 Browser E2E](issues/11-browser-e2e.md): Playwright на реальном сервере и БД, CI-job с docker-compose и артефактами.
- [15 Генерируемый клиентский SDK](issues/15-generated-client-sdk.md): TypeSpec/OpenAPI/Go-типы/TS SDK/бандл одной командой; форма бронирования через SDK.
- [16 Частичное наложение и эксперимент](issues/16-conflict-coverage.md): 60/30 минут → `409`, встык → `201`; тест падал при нарушенном правиле и прошёл после восстановления.
- **12 Deploy/README/asciinema** — `ready-for-human`: публичный URL https://calendar-qm49.onrender.com работает; осталась asciinema.
- [13 CI checks gate](issues/13-ci-checks.md): CI с Postgres-сервисом, generate diff (изменённые и новые файлы), CSS и Go-тесты; branch protection — настройка репозитория.
- [14 Release-please](issues/14-release-please.md): release PR и changelog из Conventional Commits на `main`.

## Not yet specified

- Нет открытого тумана: оставшиеся детали зафиксированы в тикетах 06–14.

## Out of scope

- Авторизация, личные кабинеты, несколько владельцев.
- Внешние календари, email/SMS/telegram-уведомления.
- Перенос встречи, отмена гостем, выбор таймзоны гостем.
- Редактирование типа встречи после создания, пагинация, аудит.
