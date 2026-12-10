
APP_NAME := lms-api
MAIN_PATH := ./cmd/api/main.go
BIN_DIR := ./bin
BIN_PATH := $(BIN_DIR)/$(APP_NAME)

MIGRATIONS_DIR := ./migrations

# Load environment variables
ifneq (,$(wildcard .env))
include .env
export
endif

# PostgreSQL DSN
DB_URL := postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)&TimeZone=$(DB_TIMEZONE)

# Migration configuration
MIGRATE := migrate -path $(MIGRATIONS_DIR) -database "$(DB_URL)"
MIGRATE_STEPS ?= 1

.PHONY: help run build test test-coverage tidy clean \
        migrate-up migrate-down migrate-version \
        migrate-create migrate-force

## List of commands
help:
	@echo "Command usage: make [command]"
	@echo ""
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'

## Run application
run:
	go run $(MAIN_PATH)

## Build application
build:
	@echo "Building binary $(APP_NAME)..."
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_PATH) $(MAIN_PATH)

## Run unit tests
test:
	go test -v ./...

## Run tests with coverage
test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

## Clean and tidy dependencies
tidy:
	go mod tidy

## Run all migrations
migrate-up: check-db-config
	$(MIGRATE) up

## Rollback migration(s)
migrate-down: check-db-config
	$(MIGRATE) down $(MIGRATE_STEPS)

## View migration version
migrate-version: check-db-config
	$(MIGRATE) version

## Create new migration
migrate-create:
	@if [ -z "$(NAME)" ]; then \
		echo "Usage: make migrate-create NAME=create_courses"; \
		exit 1; \
	fi
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(NAME)

## Force migration version (use carefully)
migrate-force: check-db-config
	@if [ -z "$(VERSION)" ]; then \
		echo "Usage: make migrate-force VERSION=1"; \
		exit 1; \
	fi
	$(MIGRATE) force $(VERSION)

## Validate database configuration
check-db-config:
	@if [ -z "$(DB_HOST)" ] || \
	    [ -z "$(DB_PORT)" ] || \
	    [ -z "$(DB_USER)" ] || \
	    [ -z "$(DB_NAME)" ] || \
	    [ -z "$(DB_SSLMODE)" ]; then \
		echo "Error: Database configuration is incomplete. Check .env"; \
		exit 1; \
	fi

## Clean binary, logs, and coverage
clean:
	rm -rf $(BIN_DIR)
	rm -f ./logs/*.log
	rm -f coverage.out
