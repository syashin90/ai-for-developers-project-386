# 14: Release-please

**What to build:** Автоматические release PR и changelog на основе Conventional Commits.

**Blocked by:** None (can start immediately)

**Status:** resolved

- [x] Workflow release-please запускается на основной ветке.
- [x] Коммиты следуют Conventional Commits по правилу из `AGENTS.md`.
- [x] Release PR обновляет changelog и версию.
- [x] Настройка описана в README/AGENTS.

## Answer

Добавлен workflow `release-please` на push в `main` с `release-type: simple` и правами `contents: write`, `pull-requests: write`. Он собирает release PR и changelog из Conventional Commits. Правило коммитов уже зафиксировано в `AGENTS.md`, настройка описана в README.

## Commits

- [`3825cdc`](https://github.com/syashin90/ai-for-developers-project-386/commit/3825cdc) — `ci: add postgres checks and release-please`.
- [`4689dc6`](https://github.com/syashin90/ai-for-developers-project-386/commit/4689dc6) — `ci: run verify as the single gate`.
