# 13: CI checks gate

**What to build:** Каждый push и pull request прогоняет те же проверки, что и локально, включая актуальность контракта и API-интеграцию с Postgres.

**Blocked by:** 06 — Tracer bullet: список типов встреч

**Status:** ready-for-agent

- [ ] CI запускает `mise run check` на каждый push и pull request.
- [ ] Go-тесты включают API-интеграцию с Postgres-сервисом.
- [ ] CI падает, если `make generate` оставляет diff в контракте или сгенерированных Go-типах.
- [ ] Проверка актуальности CSS входит в CI.
- [ ] Красный CI виден в PR и блокирует слияние.
