git_sha  := $(shell git rev-parse --short=8 HEAD)
image    := gcr.io/julython/julython-go:$(git_sha)

default: help

ifneq (,$(wildcard .env))
    include .env
    export
endif

export TZ=UTC

COMPOSE_CMD := $(shell command -v docker-compose >/dev/null 2>&1 && echo docker-compose || echo docker compose)

# ============================================
# Platform detection (for Tailwind binary)
# ============================================

UNAME_S := $(shell uname -s)
UNAME_M := $(shell uname -m)
ifeq ($(UNAME_S),Darwin)
    ifeq ($(UNAME_M),arm64)
        TAILWIND_PLATFORM := macos-arm64
    else
        TAILWIND_PLATFORM := macos-x64
    endif
else
    ifeq ($(UNAME_M),aarch64)
        TAILWIND_PLATFORM := linux-arm64
    else
        TAILWIND_PLATFORM := linux-x64
    endif
endif

TAILWIND_VERSION := 4.3.5
HTMX_VERSION     := 2.0.8
MERMAID_VERSION  := 11.4.1
WEBLLM_VERSION   := 0.2.89
TAILWIND_BIN     := bin/tailwindcss
TAILWIND_URL     := https://github.com/tailwindlabs/tailwindcss/releases/download/v$(TAILWIND_VERSION)/tailwindcss-$(TAILWIND_PLATFORM)
HTMX_URL         := https://unpkg.com/htmx.org@$(HTMX_VERSION)/dist/htmx.min.js
HTMX_DEST        := web/assets/htmx-$(HTMX_VERSION).min.js
MERMAID_URL      := https://cdn.jsdelivr.net/npm/mermaid@$(MERMAID_VERSION)/dist/mermaid.min.js
MERMAID_DEST     := web/assets/mermaid-$(MERMAID_VERSION).min.js
WEBLLM_TGZ_URL    := https://registry.npmjs.org/@mlc-ai/web-llm/-/web-llm-$(WEBLLM_VERSION).tgz
WEBLLM_VENDOR_DIR := web/vendor/mlc-web-llm
WEBLLM_TGZ        := tmp/web-llm-$(WEBLLM_VERSION).tgz
WEBLLM_STAMP      := tmp/web-llm-$(WEBLLM_VERSION).stamp
LOCALES_DIR      := internal/i18n/locales
DATABASE_URL     ?= postgres://postgres:postgres@localhost:5432/july?sslmode=disable

# ============================================
# Setup
# ============================================

.env: dotenv
	@if [ ! -f .env ]; then \
		cp dotenv .env && \
		echo "✓ Created .env from dotenv"; \
	else \
		echo "✓ .env already exists"; \
	fi

setup: .env $(TAILWIND_BIN) $(HTMX_DEST) $(MERMAID_DEST) $(WEBLLM_VENDOR_DIR)/lib/index.js ## Setup project, install dev tools, and vendor assets
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.30.0
	go install github.com/a-h/templ/cmd/templ@v0.3.1001
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.19.1
	go install github.com/air-verse/air@v1.61.7
	go install gotest.tools/gotestsum@v1.13.0
ifndef CI
	go install golang.org/x/tools/gopls@latest
endif
	go mod tidy

$(TAILWIND_BIN):
	@mkdir -p bin
	@echo "→ Downloading Tailwind CSS v$(TAILWIND_VERSION) ($(TAILWIND_PLATFORM))..."
	@curl -fsSL $(TAILWIND_URL) -o $@
	@chmod +x $@
	@echo "✓ $(TAILWIND_BIN)"

$(HTMX_DEST):
	@mkdir -p web/assets
	@echo "→ Downloading HTMX v$(HTMX_VERSION)..."
	@curl -fsSL $(HTMX_URL) -o $@
	@echo "✓ $(HTMX_DEST)"

$(MERMAID_DEST):
	@mkdir -p web/assets
	@echo "→ Downloading Mermaid v$(MERMAID_VERSION)..."
	@curl -fsSL $(MERMAID_URL) -o $@
	@echo "✓ $(MERMAID_DEST)"

# @mlc-ai/web-llm from npm (not committed; see web/vendor/ in .gitignore). Run make setup before make generate.
$(WEBLLM_STAMP):
	@mkdir -p tmp
	@echo "→ Downloading @mlc-ai/web-llm v$(WEBLLM_VERSION)..."
	@curl -fsSL $(WEBLLM_TGZ_URL) -o $(WEBLLM_TGZ)
	@touch $@

$(WEBLLM_VENDOR_DIR)/lib/index.js: $(WEBLLM_STAMP)
	@rm -rf $(WEBLLM_VENDOR_DIR)
	@mkdir -p $(WEBLLM_VENDOR_DIR)
	@tar -xzf $(WEBLLM_TGZ) -C $(WEBLLM_VENDOR_DIR) --strip-components=1 package
	@echo "✓ $(WEBLLM_VENDOR_DIR)"

compose-deps:  ## Run shared services
	$(COMPOSE_CMD) up -d postgres adminer db_create db_migrate

up: generate ## Run the shared services in docker
	$(COMPOSE_CMD) up api smee --build

down:  ## Stop the docker services
	$(COMPOSE_CMD) down

# ============================================
# Development
# ============================================

dev: ## Run the site locally in dev mode
	air -c .air.toml

run: generate  ## Run the site like in production
	go run cmd/server/main.go

compile: generate  ## Compile the source
	go build -o bin/july ./cmd/server

build: generate ## Build docker image
	docker build --platform linux/amd64 . -t $(image)

push:  ## Push docker image
	docker push $(image)

deploy:  ## Deploy to gcloud
	gcloud run deploy julython-go \
		--image $(image) \
		--platform managed \
		--region us-central1 \
		--allow-unauthenticated

clean:  ## Clean up build artifacts (keeps vendored assets)
	rm -rf tmp bin coverage.out
	rm -f web/assets/tailwind*.css
	rm -f internal/components/assets_gen.go

# ============================================
# Code Generation
# ============================================

generate: sqlc templ tailwind  ## Generate sql, templ, and asset files

sqlc:  ## Generate sqlc files
	sqlc generate

templ:  ## Generate templ files
	templ generate

tailwind:  ## Build Tailwind + asset manifest (needs make setup for web/vendor WebLLM)
	go run ./cmd/assetgen

# ============================================
# Testing
# ============================================

test-clean:
	go clean -testcache

tests  ?= ./...
test:  ## Run the tests (args: e.g. make test tests=./internal/webhooks/ args="-run TestFoo/Bar")
	gotestsum --format short -- -race $(tests) $(args)

test-failed:  ## Run the tests, re-running failures until they pass (flaky mitigation; data races are not retried)
	gotestsum --format short --rerun-fails --rerun-fails-abort-on-data-race --packages="$(tests)" -- -race $(args)

test-v: test-clean  ## Run the tests with verbose output
	gotestsum --format short-verbose -- -race $(tests) $(args)

e2e   ?= ./test/e2e
test-e2e:  ## Run end-to-end tests (requires Docker; builds the server from source)
	gotestsum --format short-verbose -- -race -tags=e2e $(args) $(e2e)

test-cover: test-clean  ## Run tests and generate coverage report
	gotestsum --format testname -- -coverprofile=coverage.out -coverpkg=./internal/... ./...
	go tool cover -func=coverage.out | grep -v 100.0
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

test-watch:  ## Run the tests in watch mode
	gotestsum --watch --format testname

# ============================================
# Database Migrations
# ============================================

migrate-up:  ## Migrate the database up
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:  ## Migrate the database down
	migrate -path migrations -database "$(DATABASE_URL)" down 1

migrate-new:  ## New migration (make migrate-new name=description_here)
	@if [ -z "$(name)" ]; then echo "Usage: make migrate-new name=description"; exit 1; fi
	migrate create -ext sql -dir migrations -format "20060102" $(name)

migrate-status:  ## Show the migration status
	migrate -path migrations -database "$(DATABASE_URL)" version

migrate-prod-up:  ## Migrate production up
	migrate -path migrations -database "$(PROD_DATABASE_URL)" up

migrate-prod-down:  ## Migrate production down
	migrate -path migrations -database "$(PROD_DATABASE_URL)" down 1

migrate-prod-status:  ## Show production status
	migrate -path migrations -database "$(PROD_DATABASE_URL)" version

create-game:  ## Create a new game
	go run ./cmd/creategame $(args)

# ============================================
# i18n
# ============================================

i18n:  ## Sync missing i18n keys to locale files
	go run ./cmd/i18nsync $(args) -locales=$(LOCALES_DIR)

# ============================================
# Help
# ============================================

help:  ## Help is on the way
	@echo "Julython golang application"
	@echo ""
	@echo "Available Commands:"
	@grep -h '^[a-zA-Z]' $(MAKEFILE_LIST) | awk -F ':.*?## ' 'NF==2 {printf "   %-20s%s\n", $$1, $$2}' | sort

.PHONY: help setup dev run build push deploy test clean generate sqlc templ tailwind \
        compose-up compose-down migrate-up migrate-down migrate-new migrate-status \
        migrate-prod-up migrate-prod-down migrate-prod-status i18n test-v test-failed \
        test-e2e test-cover test-watch compile
