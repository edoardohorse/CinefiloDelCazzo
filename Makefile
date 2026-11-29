# Makefile - CinefiloDelCazzo (Go + SolidJS). Run `make` to list the targets.
# The gateway, login and production Postgres live in the edoardohorse_infra repo.

.DEFAULT_GOAL := help
SHELL := /bin/bash

PROD     := docker compose
DEV      := docker compose -f docker-compose.dev.yml
# Go is not needed locally: Go commands run in the official image.
GO_IMAGE := golang:1.26-alpine
GO_RUN   := docker run --rm -v $(CURDIR)/api:/src -w /src -v cinefilo-gomod:/go/pkg/mod --network host
DEV_DB   := postgres://cinefilo:cinefilo@localhost:5432/cinefilo?sslmode=disable
TEST_DB  := postgres://cinefilo:cinefilo@localhost:5432/cinefilo_test?sslmode=disable
VERSION  := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
# Remote deploy (make deploy): the VM is too small to build, so the image is built here.
DEPLOY_HOST ?= $(shell grep -s '^DEPLOY_HOST=' .env | cut -d= -f2- | sed 's/[[:space:]]*#.*//')
DEPLOY_DIR  ?= $(or $(shell grep -s '^DEPLOY_DIR=' .env | cut -d= -f2- | sed 's/[[:space:]]*#.*//'),CinefiloDelCazzo)
BASE_PATH   := $(or $(shell grep -s '^PUBLIC_BASE_PATH=' .env | cut -d= -f2-),/cinefilodelcazzo)
IMAGE       := cinefilo:$(VERSION)
# Go API container for local dev, shared by dev-api and dev.
API_RUN  = $(GO_RUN) --name cinefilo-dev-api -e DATABASE_URL="$(DEV_DB)" -e TRUSTED_PROXY=127.0.0.1/32 \
	-e TMDB_API_TOKEN="$$(grep -s '^TMDB_API_TOKEN=' .env | cut -d= -f2-)"

.PHONY: help env install vapid prod-up prod-down prod-logs prod-update prod-build deploy db dev dev-api dev-web test test-api test-web lint clean

help: ## Show this help
	@echo "Usage: make <target>"
	@echo
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

env: ## Create .env from .env.default (if missing)
	@test -f .env && echo ".env already exists" || (cp .env.default .env && echo "Created .env: set DATABASE_URL")

vapid: ## Print a new VAPID key pair for push notifications (paste into the production .env)
	@$(GO_RUN) $(GO_IMAGE) go run ./cmd/vapid

install: ## Install the frontend dependencies
	cd web && npm install

# --- Production (needs the infra running: networks infra_cinefilo and infra_db) ---

prod-up: env ## Build the image and start/update the app behind the gateway
	CINEFILO_VERSION=$(VERSION) $(PROD) up -d --build --wait

prod-down: ## Stop the app (data lives in the infra Postgres)
	$(PROD) down

prod-logs: ## Follow the app logs
	$(PROD) logs -f --tail=100

prod-update: ## git pull, rebuild the image and restart
	git pull --ff-only
	$(MAKE) --no-print-directory prod-up

prod-build: ## Build the production image locally (cinefilo:<version>)
	docker build --build-arg CINEFILO_BASE=$(BASE_PATH)/ --build-arg CINEFILO_VERSION=$(VERSION) -t $(IMAGE) .

deploy: prod-build ## Build here, copy image + compose file to DEPLOY_HOST over ssh and restart
	@test -n "$(DEPLOY_HOST)" || { echo "set DEPLOY_HOST (user@host) in .env or on the command line"; exit 1; }
	@case "$(VERSION)" in *-dirty) echo "warning: deploying uncommitted changes ($(VERSION))";; esac
	docker save $(IMAGE) | gzip | ssh $(DEPLOY_HOST) 'gunzip | docker load'
	ssh $(DEPLOY_HOST) 'mkdir -p $(DEPLOY_DIR)'
	scp docker-compose.yml $(DEPLOY_HOST):$(DEPLOY_DIR)/
	ssh $(DEPLOY_HOST) 'cd $(DEPLOY_DIR) && CINEFILO_VERSION=$(VERSION) docker compose up -d --no-build --wait'

# --- Development ---

db: ## Start the dev Postgres (127.0.0.1:5432)
	$(DEV) up -d --wait postgres

dev: db ## API on :8080 and Vite on :3000 together (Ctrl+C stops both)
	@trap 'docker stop cinefilo-dev-api >/dev/null 2>&1' EXIT; \
		$(API_RUN) $(GO_IMAGE) go run ./cmd/api & \
		cd web && npm run dev

dev-api: db ## Go API on :8080 against the dev Postgres
	$(API_RUN) -it $(GO_IMAGE) go run ./cmd/api

dev-web: ## Vite on :3000 (proxies /api to :8080 as user "dev")
	cd web && npm run dev

test: test-api test-web ## Run all tests

test-api: db ## Go tests, including the Postgres integration tests
	$(DEV) exec -T postgres sh -c \
		'psql -U cinefilo -d cinefilo -tc "SELECT 1 FROM pg_database WHERE datname = '"'"'cinefilo_test'"'"'" | grep -q 1 || createdb -U cinefilo cinefilo_test'
	$(GO_RUN) -e TEST_DATABASE_URL="$(TEST_DB)" $(GO_IMAGE) go test -p 1 ./... # -p 1: integration tests share the test DB

test-web: ## Frontend tests (vitest)
	cd web && npm test

lint: ## gofmt + go vet, frontend typecheck and oxlint
	$(GO_RUN) $(GO_IMAGE) sh -c 'test -z "$$(gofmt -l .)" && go vet ./...'
	cd web && npx tsc --noEmit && npm run lint

clean: ## Remove the frontend build
	rm -rf web/dist
