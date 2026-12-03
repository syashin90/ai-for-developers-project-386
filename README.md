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
- Contract-first: TypeSpec → OpenAPI 3.0 → сгенерированные Go-типы.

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

## Проверки

Одна команда — локально и в GitHub Actions:

```bash
mise run check   # или make check без mise
```

Она запускает:

- `gofmt`-проверку;
- `go vet`;
- `staticcheck` (версия зафиксирована);
- `go test ./...`;
- сборку бинарника;
- проверку, что скомпилированный CSS не устарел.

CI вызывается на каждый push и pull request: [`.github/workflows/ci.yml`](.github/workflows/ci.yml). В CI поднимается Postgres, поэтому интеграционные тесты идут с реальной БД.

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
internal/         конфигурация, БД, health, сервер
migrations/       embedded goose-миграции
web/templates/    Go-шаблоны
web/static/       статика
docs/             требования и ADR
```

## Статус

Каркас приложения:

- [x] Go-сервер с graceful shutdown и `/healthz`;
- [x] Postgres, goose-миграции, авто-применение;
- [x] серверный фронтенд (шаблоны + статика) открывается;
- [x] главная страница ведёт на `/book` и `/events` (заглушки);
- [x] тесты главной страницы и переходов;
- [x] дымовой тест запуска;
- [x] линтеры и `make check`;
- [x] CI на каждый push;
- [x] `AGENTS.md`, `GLOSSARY.md`, ADR.

Дальше: TypeSpec-контракт, типы встреч, слоты, бронирование, админка, E2E, деплой.

## Демо

Asciinema-запись появится после реализации сценария бронирования.

---

<details>
<summary>Автоматические тесты Хекслета</summary>

Тесты запускаются на каждый коммит. За запуск отвечает файл `.github/workflows/hexlet-check.yml` — не удаляйте и не переименовывайте ни его, ни репозиторий.

</details>

## О Хекслете

[Хекслет](https://ru.hexlet.io/) — школа программирования: авторские программы обучения с практикой, поддержкой наставников и реальными проектами, которые остаются в резюме. Этот репозиторий — один из таких проектов.
