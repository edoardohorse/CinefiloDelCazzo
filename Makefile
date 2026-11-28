# Makefile - Cinefilo (Go + SolidJS). `make` per l'elenco dei comandi.
# Gateway, login e Postgres di produzione stanno nel repo edoardohorse_infra.

.DEFAULT_GOAL := help
SHELL := /bin/bash

PROD     := docker compose
DEV      := docker compose -f docker-compose.dev.yml
# Go non serve in locale: i comandi Go girano nell'immagine ufficiale.
GO_IMAGE := golang:1.26-alpine
GO_RUN   := docker run --rm -v $(CURDIR)/api:/src -w /src -v cinefilo-gomod:/go/pkg/mod --network host
DEV_DB   := postgres://cinefilo:cinefilo@localhost:5432/cinefilo?sslmode=disable
TEST_DB  := postgres://cinefilo:cinefilo@localhost:5432/cinefilo_test?sslmode=disable
COMMIT   := $(shell git rev-parse --short HEAD 2>/dev/null || echo sviluppo)

.PHONY: help env install prod-up prod-down prod-logs prod-aggiorna db dev-api dev-web test test-api test-web lint clean

help: ## Mostra questo aiuto
	@echo "Uso: make <target>"
	@echo
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

env: ## Crea .env da .env.default (se manca)
	@test -f .env && echo ".env esiste già" || (cp .env.default .env && echo "Creato .env: imposta DATABASE_URL")

install: ## Installa le dipendenze del frontend
	cd web && npm install

# --- Produzione (richiede l'infra avviata: reti infra_cinefilo e infra_db) ---

prod-up: env ## Compila l'immagine e avvia/aggiorna l'app dietro il gateway
	CINEFILO_COMMIT=$(COMMIT) $(PROD) up -d --build --wait

prod-down: ## Ferma l'app (i dati sono nel Postgres dell'infra)
	$(PROD) down

prod-logs: ## Log dell'app
	$(PROD) logs -f --tail=100

prod-aggiorna: ## git pull, nuova immagine e riavvio
	git pull --ff-only
	$(MAKE) --no-print-directory prod-up

# --- Sviluppo ---

db: ## Avvia il Postgres di sviluppo (127.0.0.1:5432)
	$(DEV) up -d --wait postgres

dev-api: db ## API Go su :8080 contro il Postgres di sviluppo
	$(GO_RUN) -it -e DATABASE_URL="$(DEV_DB)" -e TRUSTED_PROXY=127.0.0.1/32 \
		-e TMDB_API_TOKEN="$$(grep -s '^TMDB_API_TOKEN=' .env | cut -d= -f2-)" \
		$(GO_IMAGE) go run ./cmd/api

dev-web: ## Vite su :5173 (proxy /api -> :8080 come utente "dev")
	cd web && npm run dev

test: test-api test-web ## Esegue tutti i test

test-api: db ## Test Go, inclusi quelli d'integrazione su Postgres
	$(DEV) exec -T postgres sh -c \
		'psql -U cinefilo -d cinefilo -tc "SELECT 1 FROM pg_database WHERE datname = '"'"'cinefilo_test'"'"'" | grep -q 1 || createdb -U cinefilo cinefilo_test'
	$(GO_RUN) -e TEST_DATABASE_URL="$(TEST_DB)" $(GO_IMAGE) go test ./...

test-web: ## Test del frontend (vitest)
	cd web && npm test

lint: ## gofmt + go vet, typecheck e oxlint del frontend
	$(GO_RUN) $(GO_IMAGE) sh -c 'test -z "$$(gofmt -l .)" && go vet ./...'
	cd web && npx tsc --noEmit && npm run lint

clean: ## Rimuove la build del frontend
	rm -rf web/dist
