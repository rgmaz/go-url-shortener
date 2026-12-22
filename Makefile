-include .env
export

MAIN_PACKAGE_PATH := ./cmd/server
BINARY_PATH := ./bin/server
MIGRATIONS_DIR := ./database/migrations

# --- Helpers ---

.PHONY: help
## help: print this help message
help:
	@echo 'Usage:'
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'

# --- Quality Control & Formatting ---

.PHONY: tidy
## tidy: tidy modfiles, run go fix, and format all .go files
tidy:
	go mod tidy -v
	go fix ./...
	go fmt ./...

.PHONY: audit
## audit: run read-only quality control checks
audit:
	go mod tidy -diff
	go vet ./...
	@test -z "$$(gofmt -l .)" || (echo "Unformatted files found:" && gofmt -l . && exit 1)

# --- Development & Build ---

.PHONY: test
## test: run all tests with race detector
test:
	go test ./...

.PHONY: build
## build: build the application binary
build:
	go build -o $(BINARY_PATH) $(MAIN_PACKAGE_PATH)

.PHONY: run
## run: build and run the server
run: build
	$(BINARY_PATH)

.PHONY: all
## all: run audit, test, and build
all: audit test build

# --- Code Generation (sqlc) ---

.PHONY: sqlc
## sqlc: generate Go code from SQL queries
sqlc:
	sqlc generate

# --- Database Migrations (goose) ---

.PHONY: migrate-up
## migrate-up: apply all pending database migrations
migrate-up:
	@test -n "$(DATABASE_URL)" || (echo "Error: DB_URL is not set"; exit 1)
	@goose -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" up

.PHONY: migrate-down
## migrate-down: roll back the most recent database migration
migrate-down:
	@test -n "$(DATABASE_URL)" || (echo "Error: DB_URL is not set"; exit 1)
	@goose -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" down

.PHONY: migrate-status
## migrate-status: print the status of all migrations
migrate-status:
	@test -n "$(DATABASE_URL)" || (echo "Error: DB_URL is not set"; exit 1)
	@goose -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" status

.PHONY: migrate-create
## migrate-create: create a new migration file (usage: make migrate-create name=add_users)
migrate-create:
	@test -n "$(name)" || (echo "Usage: make migrate-create name=<migration_name>"; exit 1)
	@goose -dir $(MIGRATIONS_DIR) create $(name) sql
