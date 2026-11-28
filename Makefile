# Makefile - CinefiloDelCazzo (Go API + SolidJS + Authelia + Postgres 18)
# Esegui `make` o `make help` per l'elenco dei comandi.

.DEFAULT_GOAL := help
SHELL := /bin/bash

COMPOSE  := docker compose
# Go non serve in locale: i comandi Go girano nell'immagine ufficiale.
GO_IMAGE := golang:1.26-alpine
GO_RUN   := docker run --rm -v $(CURDIR)/api:/src -w /src -v cinefilo-gomod:/go/pkg/mod --network host
LOAD_ENV := set -a && . ./.env && set +a
DEV_DB   := postgres://cinefilo:$${POSTGRES_PASSWORD}@localhost:5432/cinefilo?sslmode=disable
TEST_DB  := postgres://cinefilo:$${POSTGRES_PASSWORD}@localhost:5432/cinefilo_test?sslmode=disable

.PHONY: help env users install up down logs ps db dev-api dev-web test test-api test-web lint build clean

help: ## Mostra questo aiuto
	@echo "Uso: make <target>"
	@echo
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

env: ## Crea .env da .env.default con segreti casuali (se manca)
	@if [ -f .env ]; then echo ".env esiste già, non lo tocco"; else \
		cp .env.default .env; \
		for k in POSTGRES_PASSWORD AUTHELIA_DB_PASSWORD AUTHELIA_JWT_SECRET AUTHELIA_SESSION_SECRET AUTHELIA_STORAGE_ENCRYPTION_KEY; do \
			sed -i "s|^$$k=.*|$$k=$$(openssl rand -hex 32)|" .env; \
		done; echo "Creato .env"; fi

users: ## Crea deploy/authelia/users_database.yml (utente demo/demo) se manca
	@test -f deploy/authelia/users_database.yml || cp deploy/authelia/users_database.example.yml deploy/authelia/users_database.yml

install: ## Installa le dipendenze del frontend
	cd web && npm install

up: env users ## Avvia tutto lo stack su https://cinefilo.localhost (login demo/demo)
	$(COMPOSE) up -d --build

down: ## Ferma lo stack
	$(COMPOSE) down

logs: ## Segue i log dello stack
	$(COMPOSE) logs -f

ps: ## Stato dei container
	$(COMPOSE) ps

db: env ## Avvia solo Postgres (per lo sviluppo locale)
	$(COMPOSE) up -d --wait postgres

dev-api: db ## Avvia l'API Go su :8080 contro il Postgres locale
	$(LOAD_ENV) && $(GO_RUN) -it -e DATABASE_URL="$(DEV_DB)" -e TRUSTED_PROXY=127.0.0.1/32 \
		$(GO_IMAGE) go run ./cmd/api

dev-web: ## Avvia Vite su :5173 (proxy /api -> :8080 come utente "dev")
	cd web && npm run dev

test: test-api test-web ## Esegue tutti i test

test-api: db ## Test Go, inclusi quelli d'integrazione su Postgres
	$(LOAD_ENV) && $(COMPOSE) exec -T postgres sh -c \
		'psql -U cinefilo -d cinefilo -tc "SELECT 1 FROM pg_database WHERE datname = '"'"'cinefilo_test'"'"'" | grep -q 1 || createdb -U cinefilo cinefilo_test'
	$(LOAD_ENV) && $(GO_RUN) -e TEST_DATABASE_URL="$(TEST_DB)" $(GO_IMAGE) go test ./...

test-web: ## Test del frontend (vitest)
	cd web && npm test

lint: ## go vet + typecheck e oxlint del frontend
	$(GO_RUN) $(GO_IMAGE) go vet ./...
	cd web && npx tsc --noEmit && npm run lint

build: ## Compila le immagini Docker
	$(COMPOSE) build

clean: ## Rimuove la build del frontend
	rm -rf web/dist
