# 12: Деплой, README и asciinema

**What to build:** Приложение собирается в Docker-образ, стартует по `PORT` без внешних зависимостей, разворачивается на публичном URL с Postgres; README описывает MCP, хранение данных и asciinema.

**Blocked by:** 07 — Создание и архивация типов встреч; 10 — Предстоящие встречи и отмена; 13 — CI checks gate

**Status:** ready-for-human

- [x] Docker-образ собирается и запускается в контейнере.
- [x] Приложение стартует автоматически и слушает `PORT`; без БД главная отдаёт `200` в degraded-режиме.
- [x] Подготовлены Railway (`railway.json`) и Render (`render.yaml`) конфигурации.
- [x] Проектная MCP-конфигурация Railway с OAuth без секретов.
- [ ] Публичный деплой использует Postgres; миграции применяются на старте; `/healthz` → `200`.
- [ ] Публичный URL добавлен в README.
- [x] README описывает MCP, установку, env, запуск, тесты и хранение данных.
- [ ] Asciinema показывает сценарий гостя.
- [x] `mise run check` зелёный.

## Answer

Dockerfile собирается и запускается по `PORT`; без `DATABASE_URL` приложение стартует, главная отвечает `200`, `/healthz` — `503`. Добавлены `railway.json`, `render.yaml`, `.opencode/opencode.jsonc` с hosted MCP `render` и `railway` (OAuth, без токенов) и README с порядком подключения, Render/Railway-вариантами и правилом хранения данных. Публичный деплой и asciinema требуют аккаунтов/записи человека.
