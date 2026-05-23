-include .env

MIGRATIONS_DIR=migrations
APP_CMD=./cmd/orgstructureapi
APP_NAME=org-structure-api

.PHONY: run build test test-v test-handlers test-department test-employee \
	migrate-create migrate-up migrate-down migrate-status migrate-reset tidy

run:
	go run $(APP_CMD)

build:
	go build -o bin/$(APP_NAME) $(APP_CMD)

test:
	go test ./...

test-v:
	go test ./... -v

tidy:
	go mod tidy

migrate-create:
	goose -dir $(MIGRATIONS_DIR) create $(name) sql

migrate-up:
	goose -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" up

migrate-down:
	goose -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" down

migrate-status:
	goose -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" status

migrate-reset:
	goose -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" reset