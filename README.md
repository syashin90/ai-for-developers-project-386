# Календарь звонков

[![hexlet-check](https://github.com/syashin90/ai-for-developers-project-386/actions/workflows/hexlet-check.yml/badge.svg)](https://github.com/syashin90/ai-for-developers-project-386/actions)
[![CI](https://github.com/syashin90/ai-for-developers-project-386/actions/workflows/ci.yml/badge.svg)](https://github.com/syashin90/ai-for-developers-project-386/actions)

Сервис бронирования встреч: один предопределённый владелец создаёт типы встреч, гость без регистрации выбирает свободный слот на ближайшие 14 дней. Время хранится и отображается в UTC.

Учебный проект Хекслета: https://ru.hexlet.io/programs/ai-for-developers
Как это должно работать: https://files.hexlet.app/a/2ipc5m

## Документация

- [Требования и сценарии](docs/requirements.md) — роли, потоки, обязательные функции, ограничения и требования к генерации клиента.
- [Спецификация бронирования](docs/specs/booking.md) — доменные правила, API, ошибки и границы тестирования.
- [Карта решений wayfinder](.scratch/wayfinder/map.md) — решения и тикеты следующего этапа (локальный markdown-трекер).
- [GLOSSARY.md](GLOSSARY.md) — словарь предметной области.
- [docs/adr/](docs/adr/) — принятые архитектурные решения.
- [AGENTS.md](AGENTS.md) — рабочие команды, структура и соглашения для человека и агента.

## Стек

- **Go 1.22.12**, стандартный `net/http`, `pgx/v5`.
- **Postgres 16**, миграции [goose](https://github.com/pressly/goose).
- **Go templates + HTMX + Tailwind** — Tailwind компилируется в `web/static/app.css`, Node нужен только для сборки стилей.
- **Docker / Docker Compose**.
- **[mise](https://mise.jdx.dev)** — версии инструментов и задачи; Go и Node зафиксированы в `mise.toml`.
- Contract-first: TypeSpec → OpenAPI 3.0 → Go-типы, сгенерированные `net/http`-маршруты и TypeScript SDK для формы бронирования.

## Быстрый старт

Всё в Docker:

```bash
docker compose up --build -d
# http://localhost:8080
# http://localhost:8080/healthz
```

Локально с [mise](https://mise.jdx.dev) (версии Go и Node зафиксированы в `mise.toml`):

```bash
mise install
mise run setup   # Go- и Node-зависимости
mise run db      # Postgres в фоне
mise run seed    # демо-тип встречи
mise run run     # http://localhost:8080
```

Без mise — те же действия через `make`:

```bash
make setup
docker compose up -d db
make run
```

Остановить:

```bash
docker compose down
```

## Короткий маршрут: тип встречи → запись у владельца

После запуска из «Быстрого старта»:

1. Откройте `/admin` и создайте тип встречи: название, описание и длительность.
2. Убедитесь, что тип появился на `/` в списке активных.
3. Откройте тип, выберите дату и свободный слот, укажите имя и email и подтвердите запись.
4. Откройте `/events` — созданная запись появится в предстоящих встречах владельца.

На публичном деплое те же пути: `https://calendar-qm49.onrender.com/admin`, `/` и `/events`. Подробные сценарии с альтернативными потоками — [гость](docs/requirements.md#3-сценарий-гостя) и [владелец](docs/requirements.md#4-сценарий-владельца).

## Проверки

Одна команда — локально и в GitHub Actions:

```bash
mise run verify   # или make verify без mise
```

Она запускает:

- `gofmt`-проверку;
- `go vet`;
- `staticcheck`;
- `go test ./...` с реальным Postgres;
- сборку бинарника;
- проверку актуальности CSS;
- проверку, что TypeSpec/OpenAPI/Go-типы/сгенерированные маршруты/TS SDK/бандл не разошлись, включая новые неотслеживаемые файлы генерации;
- Playwright E2E на docker-compose с реальным сервером и БД.

Быстрый вариант без браузера — `mise run check`.

CI вызывается на каждый push и pull request: [`.github/workflows/ci.yml`](.github/workflows/ci.yml), использует ту же команду `make verify`.

## Деплой

**Публичная ссылка: https://calendar-qm49.onrender.com**

### Render (рекомендуется)

В репозитории есть [`render.yaml`](render.yaml) (Docker, health `/healthz`) и проектная MCP-конфигурация [`.opencode/opencode.jsonc`](.opencode/opencode.jsonc) с hosted MCP `https://mcp.render.com/mcp`.

Render MCP использует API-ключ через env, потому что этот клиент не поддерживает Render OAuth (dynamic client registration):

1. Создайте API key в Render → Account Settings → API Keys.
2. Задайте `RENDER_API_KEY` в окружении, из которого запускается OpenCode. В конфиг ключ не записывается: там `Bearer {env:RENDER_API_KEY}`.
3. Через Render MCP создайте Postgres и web service из репозитория; задайте `DATABASE_URL` и `AUTO_MIGRATE=true`.
4. Render собирает `Dockerfile`, сам передаёт `PORT`, приложение стартует автоматически. Проверьте `/healthz` и добавьте публичный URL в этот раздел.

Если MCP недоступен, используйте Render Dashboard → **New → Blueprint** и [`render.yaml`](render.yaml), затем создайте Postgres и задайте `DATABASE_URL`.

### Railway (альтернатива)

1. В OpenCode откройте `/mcps`, выберите `railway` и войдите через OAuth.
2. Создайте проект и Postgres. Задайте `DATABASE_URL` (connection string Postgres) и `AUTO_MIGRATE=true`.
3. Задеплойте репозиторий: Railway собирает `Dockerfile`, сам передаёт `PORT`.
4. Конфиг — [`railway.json`](railway.json).

### Запуск без БД

Без `DATABASE_URL` приложение всё равно стартует: главная отвечает `200` в degraded-режиме, `/healthz` — `503`. Для полноценной работы нужен Postgres.

### Хранение данных

- Postgres хранит данные между перезапусками app-контейнера.
- Docker Compose volume `pgdata` переживает `docker compose down`; `docker compose down -v` удаляет данные.
- Railway/Neon хранят данные в БД, пока сервис или база не удалены; перезапуск контейнера данные не сбрасывает.
- Render Postgres (free) хранит данные при перезапусках web service, но бесплатная база истекает 2027-01-08; после удаления/истечения БД данные сбрасываются. Web service на free-плане засыпает и просыпается при первом запросе.
- Без `DATABASE_URL` приложение не сохраняет данные.

## Релизы

Релизы ведёт `release-please` при пуше в `main`: собирает changelog и версию из Conventional Commits. Workflow — [`.github/workflows/release-please.yml`](.github/workflows/release-please.yml).

Дополнительные команды:

```bash
mise run test          # только тесты
mise run lint          # линтеры
mise run css           # пересобрать Tailwind CSS после правок шаблонов
mise run generate      # пересобрать OpenAPI и Go-типы из TypeSpec
mise run seed          # демо-типы встреч
mise run e2e           # Playwright E2E (нужен запущенный сервер)
mise run verify        # все проверки + E2E (Docker)
make fmt               # форматирование
make hooks             # pre-commit hook: gofmt + vet
mise run migrate       # применить миграции вручную
```

## Переменные окружения

| Переменная | По умолчанию | Назначение |
|---|---|---|
| `PORT` | `8080` | HTTP-порт |
| `DATABASE_URL` | локальный Postgres | Строка подключения |
| `AUTO_MIGRATE` | `true` | Применять миграции при старте |

## Структура

```text
cmd/app/          HTTP-приложение
cmd/migrate/      запуск миграций
cmd/seed/         демо-данные
api/              TypeSpec-контракт и OpenAPI
internal/api/     сгенерированные Go-типы
internal/booking/ слоты, валидация, пересечения
internal/store/   запросы к Postgres
internal/         конфигурация, БД, health, сервер
migrations/       embedded goose-миграции
web/templates/    Go-шаблоны
web/static/       статика
e2e/              Playwright-сценарий
docs/             требования, спецификация, ADR
```

## Статус

- [x] Go-сервер с graceful shutdown и `/healthz`;
- [x] Postgres, goose-миграции, авто-применение;
- [x] TypeSpec → OpenAPI 3.0 → Go-типы;
- [x] типы встреч: создание, список, архивация, `/admin`;
- [x] доступность на 14 дней и `/book/{id}`;
- [x] создание встречи с защитой от конфликтов и конкурентных запросов;
- [x] `/events` и отмена встречи;
- [x] unit, API-интеграционные и Playwright E2E тесты;
- [x] `mise run check`, CI с Postgres и E2E, release-please;
- [x] публичный деплой Render: https://calendar-qm49.onrender.com;
- [ ] asciinema-запись — после записи демо.

## Демо

Запись появится в `docs/demo.cast`; смотреть через `asciinema play docs/demo.cast`.

---

<details>
<summary>Автоматические тесты Хекслета</summary>

Тесты запускаются на каждый коммит. За запуск отвечает файл `.github/workflows/hexlet-check.yml` — не удаляйте и не переименовывайте ни его, ни репозиторий.

</details>

## О Хекслете

[Хекслет](https://ru.hexlet.io/) — школа программирования: авторские программы обучения с практикой, поддержкой наставников и реальными проектами, которые остаются в резюме. Этот репозиторий — один из таких проектов.
