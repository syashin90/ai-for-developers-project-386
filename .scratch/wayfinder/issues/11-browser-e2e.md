# 11: Browser E2E

**What to build:** Один браузерный сценарий гостя проходит на реальном сервере и реальной БД в CI.

**Blocked by:** 10 — Предстоящие встречи и отмена; 13 — CI checks gate

**Status:** resolved

- [x] Playwright запускается против реального сервера и Postgres, без моков API.
- [x] Сценарий: главная → тип → дата/слот → имя/email → подтверждение → слот занят → `/events` → отмена.
- [x] E2E запускается в CI на docker-compose; при падении сохраняются артефакты.
- [x] `mise run check` и E2E зелёные.

## Answer

Добавлены Playwright-конфиг и сценарий `e2e/booking.spec.js`: тест создаёт уникальный тип через реальный API, находит свободный слот, проходит браузерный flow, проверяет баннер, список `/events` и отмену, затем архивирует тип. В CI добавлен отдельный job `Browser E2E`: `docker compose up --build`, ожидание `/healthz`, установка Chromium, `make e2e`, артефакты при падении и `docker compose down`. Локальный прогон на реальном сервере и Postgres прошёл.

## Commits

- [`617c908`](https://github.com/syashin90/ai-for-developers-project-386/commit/617c908) — `test(e2e): add browser booking scenario and CI job`.
- [`daa9a72`](https://github.com/syashin90/ai-for-developers-project-386/commit/daa9a72) — `fix: address code review findings`.
- [`246c04c`](https://github.com/syashin90/ai-for-developers-project-386/commit/246c04c) — `feat(sdk): generate client and use it for booking`.
