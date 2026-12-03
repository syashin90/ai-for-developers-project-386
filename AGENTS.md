# AGENTS.md

## Project

«Календарь звонков» — Hexlet educational project: a Calendly-like booking service with one predefined owner and guest booking without registration. Go backend, Postgres, server-rendered UI. Read `docs/requirements.md` before changing product behavior.

## Agent skills

### Issue tracker

GitHub Issues for `syashin90/ai-for-developers-project-386`; use the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

Default five-role vocabulary: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` at the root and ADRs in `docs/adr/`. See `docs/agents/domain.md`.

OpenCode note: `implement-spec` and `setup-matt-pocock-skills` set `metadata.opencode/autoinvoke: true` so they stay visible in the skill catalog after installation.

## Stack

Go **1.22.12** (`mise.toml`, `go.mod`, `Dockerfile`), Node **22.23.5** (CSS build only), Postgres 16, `pgx/v5`, goose, Go templates + HTMX + Tailwind. Tailwind is compiled to `web/static/app.css`; Node is not needed at runtime. staticcheck **2024.1.1** is pinned in `Makefile`. Contract-first TypeSpec/OpenAPI comes in a later step; see `docs/requirements.md`.

## Commands

Preferred, with [mise](https://mise.jdx.dev):

| Command | Purpose |
|---|---|
| `mise run setup` | Download Go and Node dependencies. |
| `mise run db` | Start local Postgres in the background. |
| `mise run run` | Run the app on `:8080`. |
| `mise run test` | Run tests. |
| `mise run lint` | gofmt check, `go vet`, staticcheck. |
| `mise run css` | Rebuild `web/static/app.css` after template changes. |
| `mise run check` | **One command for all checks** (same as CI). |
| `mise run migrate` | Apply migrations manually. |
| `mise run hooks` | Install git hooks. |

Without mise, the same actions are Make targets: `make setup`, `make run`, `make test`, `make lint`, `make css`, `make check`, `make migrate`, `make hooks`.

`mise run check` calls `make check`: gofmt check, `go vet`, staticcheck, `go test ./...`, build, and a check that compiled CSS is up to date. CI (`.github/workflows/ci.yml`) runs `mise run check` on every push and pull request.

## Local run

```sh
mise install
mise run db          # or any Postgres on localhost:5432
mise run run         # http://localhost:8080, /healthz
```

Everything in Docker: `docker compose up --build -d`.

Environment: `PORT` (default `8080`), `DATABASE_URL`, `AUTO_MIGRATE` (default `true`).

## Layout

```text
cmd/app/          HTTP application entrypoint
cmd/migrate/      standalone migration runner
internal/         config, db, health, server
migrations/       embedded goose SQL migrations
web/              templates, static assets, embed package
docs/             requirements and ADRs
```

## Rules

- Time is stored and rendered in UTC; API timestamps are RFC3339 with `Z`.
- Booking rules are enforced server-side, never only in HTMX/JS.
- Migrations are append-only once applied.
- After changing `web/templates/`, run `mise run css` and commit the updated `web/static/app.css`.
- Generated contract files are never edited by hand.
- Do not commit secrets; use environment variables.
- Do not add CI checks outside `mise run check` / `make check`.

## Commits

Use Conventional Commits:

```text
<type>(<scope>): <summary>
```

- Types: `feat`, `fix`, `docs`, `test`, `refactor`, `chore`, `ci`, `build`.
- Summary: imperative, lowercase, no trailing period, max 72 characters.
- One logical change per commit; the body explains **why**.
- Example: `feat(booking): reject overlapping slots`
