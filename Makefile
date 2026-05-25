-include .env

MIGRATIONS_DIR=migrations
APP_CMD=./cmd/api
APP_NAME=org-structure-api

TEST_DEPARTMENT_DIR=./internal/api/http/handlers/department
TEST_EMPLOYEE_DIR=./internal/api/http/handlers/employee

.PHONY: run build test test-v test-handlers test-department test-employee \
	migrate-create migrate-up migrate-down migrate-status migrate-reset tidy \
	docker-up docker-down docker-build docker-logs docker-restart

run:
	go run $(APP_CMD)

build:
	go build -o bin/$(APP_NAME) $(APP_CMD)

test:
	go test ./...


tidy:
	go mod tidy

migrate-create:
	goose -dir $(MIGRATIONS_DIR) create $(name) sql

migrate-up:
	goose -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" up

migrate-down:
	goose -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" down

migrate-status:
	goose -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" status

migrate-reset:
	goose -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" reset

docker-up:
	docker compose up --build

docker-down:
	docker compose down

docker-build:
	docker compose build

docker-logs:
	docker compose logs -f

docker-restart:
	docker compose down
	docker compose up --build