SHELL := /bin/sh

APP := calendar
GO ?= go
GOTOOLCHAIN ?= go1.22.12
export GOTOOLCHAIN
OAPI_CODEGEN_VERSION ?= v2.6.0
DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/calendar?sslmode=disable
PORT ?= 8080

.PHONY: help setup run build test fmt fmt-check vet staticcheck lint check verify css css-check generate generate-check seed e2e migrate docker-up docker-down docker-logs hooks clean

help: ## Show available commands
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-16s\033[0m %s\n", $$1, $$2}'

setup: ## Download Go and Node dependencies
	$(GO) mod download
	npm ci

node_modules/.bin/tailwindcss: package-lock.json package.json
	npm ci

node_modules/.bin/tsp: package-lock.json package.json
	npm ci

node_modules/.bin/openapi-ts: package-lock.json package.json
	npm ci

node_modules/.bin/esbuild: package-lock.json package.json
	npm ci

css: node_modules/.bin/tailwindcss ## Build Tailwind CSS into web/static/app.css
	npm run css

css-check: node_modules/.bin/tailwindcss ## Fail if compiled CSS is stale
	@tmp="$$(mktemp)"; \
	./node_modules/.bin/tailwindcss -c tailwind.config.js -i web/static/input.css -o "$$tmp" --minify >/dev/null 2>&1; \
	if ! diff -q web/static/app.css "$$tmp" >/dev/null; then \
		echo "web/static/app.css is stale; run 'make css'"; \
		rm -f "$$tmp"; \
		exit 1; \
	fi; \
	rm -f "$$tmp"

generate: node_modules/.bin/tsp node_modules/.bin/openapi-ts node_modules/.bin/esbuild ## Generate OpenAPI, Go types, routes, TS SDK and browser bundle
	./node_modules/.bin/tsp compile api
	./node_modules/.bin/openapi-ts -i "file://$$PWD/api/openapi.yaml" -o web/sdk -c @hey-api/client-fetch
	./node_modules/.bin/esbuild web/sdk-entry.ts --bundle --format=iife --global-name=CalendarApi --outfile=web/static/sdk.js --minify
	$(GO) run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@$(OAPI_CODEGEN_VERSION) -config oapi-codegen.yaml api/openapi.yaml
	$(GO) run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@$(OAPI_CODEGEN_VERSION) -config oapi-codegen-routes.yaml api/openapi.yaml

generate-check: generate ## Fail if generated contract files have unstaged changes or new files
	@paths="api/openapi.yaml internal/api web/sdk web/static/sdk.js"; \
	changed="$$(git diff --name-only -- $$paths)"; \
	untracked="$$(git ls-files --others --exclude-standard -- $$paths)"; \
	if [ -n "$$changed" ] || [ -n "$$untracked" ]; then \
		echo "generated contract is stale; run 'make generate' and commit"; \
		[ -z "$$changed" ] || { echo "changed:"; echo "$$changed"; }; \
		[ -z "$$untracked" ] || { echo "untracked:"; echo "$$untracked"; }; \
		exit 1; \
	fi

seed: ## Seed demo event types
	DATABASE_URL="$(DATABASE_URL)" $(GO) run ./cmd/seed

node_modules/.bin/playwright: package-lock.json package.json
	npm ci

e2e: node_modules/.bin/playwright ## Run Playwright E2E against a running server
	./node_modules/.bin/playwright test

run: ## Run the app locally (requires Postgres)
	DATABASE_URL="$(DATABASE_URL)" PORT="$(PORT)" $(GO) run ./cmd/app

build: ## Build the application binary into bin/
	CGO_ENABLED=0 $(GO) build -trimpath -o bin/$(APP) ./cmd/app

test: ## Run Go tests
	$(GO) test -p 1 ./...

fmt: ## Format Go sources
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')

fmt-check: ## Fail if Go sources are not formatted
	@files="$$(gofmt -l $$(find . -name '*.go' -not -path './vendor/*'))"; \
	if [ -n "$$files" ]; then \
		echo "gofmt required for:"; \
		echo "$$files"; \
		exit 1; \
	fi

vet: ## Run go vet
	$(GO) vet ./...

staticcheck: ## Run staticcheck
	$(GO) run honnef.co/go/tools/cmd/staticcheck@2024.1.1 ./...

lint: fmt-check vet staticcheck ## Run all linters

check: lint test build css-check generate-check ## Run all checks except browser E2E

verify: ## Run all checks plus browser E2E (requires Docker)
	@set -e; \
	docker compose up -d db; \
	trap 'docker compose down' EXIT; \
	for i in $$(seq 1 60); do \
		docker compose exec -T db pg_isready -U postgres -d calendar >/dev/null 2>&1 && break; \
		sleep 1; \
	done; \
	TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/calendar?sslmode=disable" $(MAKE) check; \
	docker compose up -d --build app; \
	for i in $$(seq 1 60); do \
		curl -fsS http://localhost:8080/healthz >/dev/null 2>&1 && break; \
		sleep 1; \
	done; \
	$(MAKE) e2e

migrate: ## Apply database migrations
	DATABASE_URL="$(DATABASE_URL)" $(GO) run ./cmd/migrate

docker-up: ## Start app and Postgres with Docker
	docker compose up --build -d

docker-down: ## Stop Docker services
	docker compose down

docker-logs: ## Follow application logs
	docker compose logs -f app

hooks: ## Install git hooks (pre-commit: gofmt + vet)
	chmod +x .githooks/pre-commit
	git config core.hooksPath .githooks
	@echo "Git hooks installed from .githooks"

clean: ## Remove build artifacts
	rm -rf bin
