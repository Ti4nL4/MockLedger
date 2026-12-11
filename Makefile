SERVICES     := api indexer broadcaster worker reconciler rebuilder seed
DATABASE_URL ?= postgres://mockledger:mockledger@localhost:5432/mockledger?sslmode=disable
BIN_DIR      := bin

.PHONY: help build test vet fmt tidy up down migrate-up migrate-down migrate-new sqlc \
        contracts-build contracts-test loadtest seed web-install web-dev web-build web-lint \
        $(addprefix run-,$(SERVICES))

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-18s %s\n", $$1, $$2}'

build: ## Build all binaries into ./bin
	@mkdir -p $(BIN_DIR)
	@for s in $(SERVICES); do go build -o $(BIN_DIR)/$$s ./cmd/$$s || exit 1; done

test: ## Run all Go tests with the race detector
	go test -race -count=1 ./...

vet: ## Run go vet
	go vet ./...

fmt: ## Format Go code
	gofmt -s -w .

tidy: ## Tidy go.mod / go.sum
	go mod tidy

$(addprefix run-,$(SERVICES)): run-%: ## Run a service locally (e.g. make run-api)
	go run ./cmd/$*

up: ## Start local infrastructure
	docker compose up -d

down: ## Stop local infrastructure
	docker compose down

migrate-up: ## Apply all migrations
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down: ## Roll back the last migration
	migrate -path migrations -database "$(DATABASE_URL)" down 1

migrate-new: ## Create a new migration (make migrate-new name=xxx)
	migrate create -ext sql -dir migrations -seq $(name)

seed: ## Load development seed data (assets, sample merchants, ops users)
	go run ./cmd/seed

sqlc: ## Generate type-safe query code
	sqlc generate

contracts-build: ## Build smart contracts
	cd contracts && forge build

contracts-test: ## Run Foundry tests
	cd contracts && forge test -vvv

web-install: ## Install frontend dependencies
	cd web && npm install

web-dev: ## Run Next.js dev server on :3000
	cd web && npm run dev

web-build: ## Production build of the frontend
	cd web && npm run build

web-lint: ## Lint the frontend
	cd web && npm run lint

loadtest: ## Run k6 load test against local API
	k6 run loadtest/payout.js
