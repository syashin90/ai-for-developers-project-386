# E2E, CI и деплой

Type: task
Status: open
Blocked by: 10
Spec: ../../../docs/specs/booking.md §7.3, §7.4, §8

## Outcome

- Playwright E2E против реального сервера и Postgres: `/` → тип → дата/слот → имя/email → подтверждение → слот занят → `/events` → отмена.
- CI: E2E на docker-compose, артефакты при падении; `make generate` без diff; `mise run check`.
- Docker-образ собирается; деплой на Render + Neon; миграции на старте; публичный URL.
- README: установка, запуск, env, asciinema, ссылка на деплой.

## Acceptance criteria

- E2E зелёный в CI на реальном сервере.
- Публичный URL открывается, `/healthz` — `200`.
- README позволяет поднять проект с нуля.
- `mise run check` и CI зелёные.
