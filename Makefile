# Kalaha — backend (Go) + frontend (SvelteKit/Bun)
# Run `make help` to list available targets.

SHELL := /bin/sh
COMPOSE := docker compose

BACKEND_DIR := backend
FRONTEND_DIR := frontend

.DEFAULT_GOAL := help

## ---------------------------------------------------------------------------
## Help
## ---------------------------------------------------------------------------
.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z0-9_.-]+:.*?## .*$$' $(MAKEFILE_LIST) \
		| sort \
		| awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2}'

## ---------------------------------------------------------------------------
## Setup
## ---------------------------------------------------------------------------
.PHONY: setup
setup: setup-backend setup-frontend ## Install all dependencies

.PHONY: setup-backend
setup-backend: ## Download Go modules
	cd $(BACKEND_DIR) && go mod download

.PHONY: setup-frontend
setup-frontend: ## Install frontend dependencies with Bun
	cd $(FRONTEND_DIR) && bun install

.PHONY: env
env: ## Create root .env from .env.example if missing
	@test -f .env || (cp .env.example .env && echo "Created .env")

## ---------------------------------------------------------------------------
## Develop (run locally, no Docker)
## ---------------------------------------------------------------------------
.PHONY: dev-backend
dev-backend: ## Run the Go API server (PORT=8080)
	cd $(BACKEND_DIR) && PORT=8080 go run ./cmd/server

.PHONY: dev-frontend
dev-frontend: ## Run the SvelteKit dev server (port 5173)
	cd $(FRONTEND_DIR) && bun run dev

## ---------------------------------------------------------------------------
## Build
## ---------------------------------------------------------------------------
.PHONY: build
build: build-backend build-frontend ## Build backend binary and frontend bundle

.PHONY: build-backend
build-backend: ## Compile the Go server to backend/bin/server
	cd $(BACKEND_DIR) && go build -trimpath -ldflags="-s -w" -o bin/server ./cmd/server

.PHONY: build-frontend
build-frontend: ## Build the production frontend (adapter-node)
	cd $(FRONTEND_DIR) && bun run build

## ---------------------------------------------------------------------------
## Quality
## ---------------------------------------------------------------------------
.PHONY: test
test: ## Run Go unit tests
	cd $(BACKEND_DIR) && go test ./...

.PHONY: test-race
test-race: ## Run Go tests with the race detector
	cd $(BACKEND_DIR) && go test -race ./...

.PHONY: vet
vet: ## Run go vet
	cd $(BACKEND_DIR) && go vet ./...

.PHONY: check
check: ## Type-check the frontend (svelte-check)
	cd $(FRONTEND_DIR) && bun run check

.PHONY: lint
lint: vet check ## Run all static checks

## ---------------------------------------------------------------------------
## Train (CLI convenience wrappers around the API)
## ---------------------------------------------------------------------------
.PHONY: train
train: ## Start a training run via the API (requires server running)
	curl -fsS -X POST http://localhost:8080/api/training \
		-H 'Content-Type: application/json' \
		-d '{"name":"cli-run"}' | sed 's/,/,\n/g'

## ---------------------------------------------------------------------------
## Docker
## ---------------------------------------------------------------------------
.PHONY: up
up: ## Build and start the full stack (db + backend + frontend)
	$(COMPOSE) up --build

.PHONY: up-d
up-d: ## Start the full stack in the background
	$(COMPOSE) up --build -d

.PHONY: down
down: ## Stop the stack
	$(COMPOSE) down

.PHONY: clean-volumes
clean-volumes: ## Stop the stack and delete the database volume
	$(COMPOSE) down -v

.PHONY: logs
logs: ## Tail logs from all services
	$(COMPOSE) logs -f

.PHONY: ps
ps: ## Show running services
	$(COMPOSE) ps

.PHONY: docker-build
docker-build: ## Build all Docker images
	$(COMPOSE) build

## ---------------------------------------------------------------------------
## Housekeeping
## ---------------------------------------------------------------------------
.PHONY: fmt
fmt: ## Format Go code
	cd $(BACKEND_DIR) && go fmt ./...

.PHONY: clean
clean: ## Remove build artifacts
	rm -rf $(BACKEND_DIR)/bin
	rm -rf $(FRONTEND_DIR)/build $(FRONTEND_DIR)/.svelte-kit
