# 12: Деплой, README и asciinema

**What to build:** Приложение собирается в Docker-образ, стартует по `PORT` без внешних зависимостей, разворачивается на публичном URL с Postgres; README описывает MCP, хранение данных и asciinema.

**Blocked by:** 07 — Создание и архивация типов встреч; 10 — Предстоящие встречи и отмена; 13 — CI checks gate

**Status:** ready-for-human

- [x] Docker-образ собирается и запускается в контейнере.
- [x] Приложение стартует автоматически и слушает `PORT`; без БД главная отдаёт `200` в degraded-режиме.
- [x] Подготовлены Railway (`railway.json`) и Render (`render.yaml`) конфигурации.
- [x] Проектная MCP-конфигурация Render/Railway с OAuth/API-key без секретов в репозитории.
- [x] Публичный деплой использует Postgres; миграции применяются на старте; `/healthz` → `200`.
- [x] Публичный URL добавлен в README.
- [x] README описывает MCP, установку, env, запуск, тесты и хранение данных.
- [ ] Asciinema показывает сценарий гостя.
- [x] `mise run check` зелёный.

## Answer

Публичный деплой: **https://calendar-qm49.onrender.com** (Render, Docker, free web service + free Postgres). `/healthz` → `200`.

На публичном URL проверено:

- созданы типы «Публичный звонок 60 минут» и «Публичный звонок 30 минут»;
- создана запись гостя на `2026-12-09T09:30:00Z` → `201`;
- запись видна в `/api/bookings` и `/events`;
- пересекающаяся запись на 30 минут в `10:00` отклонена → `409 slot_taken`.

Docker стартует без `DATABASE_URL`; README описывает MCP, Render/Railway и хранение данных. Осталась только asciinema-запись.

## Commits

- [`276e284`](https://github.com/syashin90/ai-for-developers-project-386/commit/276e284) — `feat(deploy): start without database and add Railway MCP config`.
- [`e35541f`](https://github.com/syashin90/ai-for-developers-project-386/commit/e35541f) — `docs(deploy): add render blueprint and deployment guide`.
- [`162ef8c`](https://github.com/syashin90/ai-for-developers-project-386/commit/162ef8c) — `docs(deploy): publish working Render URL`.
- [`9f071f3`](https://github.com/syashin90/ai-for-developers-project-386/commit/9f071f3) — `docs(deploy): use Render API key header for MCP`.
