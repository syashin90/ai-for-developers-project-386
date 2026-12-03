SHELL := /bin/sh

APP := calendar
GO ?= go
GOTOOLCHAIN ?= go1.22.12
export GOTOOLCHAIN
DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/calendar?sslmode=disable
PORT ?= 8080

.PHONY: help setup run build test fmt fmt-check vet staticcheck lint check migrate docker-up docker-down docker-logs hooks clean

help: ## Show available commands
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-16s\033[0m %s\n", $$1, $$2}'

setup: ## Download Go dependencies
	$(GO) mod download

run: ## Run the app locally (requires Postgres)
	DATABASE_URL="$(DATABASE_URL)" PORT="$(PORT)" $(GO) run ./cmd/app

build: ## Build the application binary into bin/
	CGO_ENABLED=0 $(GO) build -trimpath -o bin/$(APP) ./cmd/app

test: ## Run Go tests
	$(GO) test ./...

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

check: lint test build ## Run all checks (same command as CI)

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
