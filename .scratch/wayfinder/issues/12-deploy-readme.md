# 12: Деплой, README и asciinema

**What to build:** Приложение собирается в Docker-образ, разворачивается на публичном URL с Postgres; README позволяет поднять проект с нуля, а asciinema показывает сценарий гостя.

**Blocked by:** 07 — Создание и архивация типов встреч; 10 — Предстоящие встречи и отмена; 13 — CI checks gate

**Status:** ready-for-human

- [x] Docker-образ собирается и запускается в контейнере.
- [x] Подготовлен Render blueprint и инструкция для Render + Neon.
- [ ] Публичный деплой использует Postgres; миграции применяются на старте; `/healthz` → `200`.
- [ ] Публичный URL добавлен в README.
- [x] README описывает установку, env, запуск, тесты и деплой.
- [ ] Asciinema показывает сценарий гостя.
- [x] `mise run check` зелёный.

## Answer

Кодовая часть готова: multi-stage Dockerfile, `render.yaml`, инструкция Render + Neon в README, `AUTO_MIGRATE=true`, health check `/healthz`. Публичный деплой и asciinema требуют внешних аккаунтов/записи и остаются за человеком. После деплоя нужно добавить URL в README и записать `docs/demo.cast`.
