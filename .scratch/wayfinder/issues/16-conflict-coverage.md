# 16: Частичное наложение и эксперимент с правилом

**What to build:** Конфликт проверяется для встреч разной длительности на частичном наложении; результат эксперимента с временно нарушенным правилом записан.

**Blocked by:** 09 — Создание встречи и конфликты

**Status:** resolved

- [x] API-тест: 60-минутная встреча в 10:00 и 30-минутная в 10:30 → `409`.
- [x] Встык после неё (11:00) → `201`.
- [x] E2E показывает понятное сообщение при конфликте слота.
- [x] Эксперимент: при временно отключённой проверке пересечения тест падает.
- [x] После восстановления правила тест проходит.
- [x] `mise run check` зелёный.

## Answer

Добавлен `TestAPIPartialOverlapDifferentDurations`: тип на 60 минут бронируется в 10:00, тип на 30 минут в 10:30 получает `409`, а в 11:00 — `201` (встык). Playwright-тест `guest sees a clear conflict message` создаёт конкурирующую бронь после загрузки формы и проверяет inline-сообщение SDK-пути.

Эксперимент с нарушенным правилом:

- Временно изменено условие `if overlaps` на `if false && overlaps`.
- `TestCreateBookingConflictAndConcurrency` упал:
  `second booking error = <nil>, want ErrSlotTaken`
- Правило восстановлено; тот же тест прошёл:
  `--- PASS: TestCreateBookingConflictAndConcurrency`

## Точные команды красного и зелёного прогонов

Тестовая БД — это обычный Postgres из `docker-compose.yml`; миграции тест применяет сам через `db.Migrate`. Отдельная схема или ручное создание таблиц не нужны.

```sh
# 1. Поднять БД и дождаться готовности
docker compose up -d db
until docker compose exec -T db pg_isready -U postgres -d calendar; do sleep 1; done

# 2. Временно сломать правило в internal/store/bookings.go:
#    заменить `if overlaps {` на `if false && overlaps {`

# 3. Красный прогон
TEST_DATABASE_URL='postgres://postgres:postgres@localhost:5432/calendar?sslmode=disable' \
GOTOOLCHAIN=go1.22.12 \
go test ./internal/store -run '^TestCreateBookingConflictAndConcurrency$' -count=1 -v

# 4. Восстановить `if overlaps {`

# 5. Зелёный прогон — та же команда
TEST_DATABASE_URL='postgres://postgres:postgres@localhost:5432/calendar?sslmode=disable' \
GOTOOLCHAIN=go1.22.12 \
go test ./internal/store -run '^TestCreateBookingConflictAndConcurrency$' -count=1 -v
```

Красный результат:

```text
=== RUN   TestCreateBookingConflictAndConcurrency
2026/12/09 13:06:33 goose: no migrations to run. current version: 1
    event_types_test.go:250: second booking error = <nil>, want ErrSlotTaken
--- FAIL: TestCreateBookingConflictAndConcurrency (0.15s)
FAIL
FAIL	github.com/syashin90/ai-for-developers-project-386/internal/store	0.565s
FAIL
```

Зелёный результат после восстановления правила:

```text
=== RUN   TestCreateBookingConflictAndConcurrency
2026/12/09 13:06:34 goose: no migrations to run. current version: 1
--- PASS: TestCreateBookingConflictAndConcurrency (0.11s)
PASS
ok  	github.com/syashin90/ai-for-developers-project-386/internal/store	0.317s
```

## Commits

- [`28e1cc3`](https://github.com/syashin90/ai-for-developers-project-386/commit/28e1cc3) — `feat(booking): create bookings with conflict protection`.
- [`daa9a72`](https://github.com/syashin90/ai-for-developers-project-386/commit/daa9a72) — `fix: address code review findings`, добавил API-интеграционный тест пересечений.
- [`246c04c`](https://github.com/syashin90/ai-for-developers-project-386/commit/246c04c) — `feat(sdk): generate client and use it for booking`, добавил `TestAPIPartialOverlapDifferentDurations` и E2E-сообщение конфликта.
