-include .env
export

MIGRATE_VERSION := v4.20.1
SWAG_VERSION := v1.16.6

# Binaries installed with `go install` land in GOPATH/bin, which may not be in PATH.
export PATH := $(PATH):$(shell go env GOPATH)/bin

# setup runs its steps in order; never run them in parallel.
.NOTPARALLEL:

.PHONY: setup run build deps install-tools db-up db-down check-env migrate-up migrate-down docs

# One-time setup for a new machine: tools, dependencies, database and migrations.
setup: check-env install-tools deps db-up migrate-up

run:
	go run ./cmd/api

build:
	go build -o calistenia-api ./cmd/api

deps:
	go mod download

install-tools:
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@$(MIGRATE_VERSION)
	go install github.com/swaggo/swag/cmd/swag@$(SWAG_VERSION)

db-up:
	docker compose up -d --wait db

db-down:
	docker compose down

check-env:
	@test -n "$(DATABASE_URL)" || (echo "DATABASE_URL is not set: create a .env file (see .env.example)"; exit 1)

migrate-up: check-env
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down: check-env
	migrate -path migrations -database "$(DATABASE_URL)" down 1

docs:
	swag init -g cmd/api/main.go --parseInternal -o docs
