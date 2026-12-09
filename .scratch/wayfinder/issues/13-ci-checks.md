# 13: CI checks gate

**What to build:** Каждый push и pull request прогоняет те же проверки, что и локально, включая актуальность контракта и API-интеграцию с Postgres.

**Blocked by:** 06 — Tracer bullet: список типов встреч

**Status:** resolved

- [x] CI запускает `mise run check` на каждый push и pull request.
- [x] Go-тесты включают API-интеграцию с Postgres-сервисом.
- [x] CI падает, если `make generate` оставляет изменённые или новые неотслеживаемые файлы контракта, Go-типов, маршрутов или SDK.
- [x] Проверка актуальности CSS входит в CI.
- [x] Красный CI виден в PR; блокировка слияния включается branch protection в настройках репозитория.

## Answer

CI-workflow поднимает `postgres:16-alpine` с базой `calendar_test`, передаёт `TEST_DATABASE_URL` и запускает `mise run check`. В проверку входят gofmt, vet, staticcheck, Go-тесты с реальным Postgres, сборка, актуальность CSS и проверка генерации TypeSpec/OpenAPI/Go-типов/маршрутов/SDK. Проверка использует `git status --porcelain` по путям генерации, поэтому ловит и изменённые, и новые неотслеживаемые файлы. Branch protection — настройка репозитория, не файл; после пуша нужно включить защиту основной ветки и сделать проверку обязательной.
