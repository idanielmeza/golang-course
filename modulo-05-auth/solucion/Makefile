.PHONY: help run build test clean dev docker-up docker-down migrate-up migrate-down

# Variables
APP_NAME = auth-system
BUILD_DIR = ./build
MAIN_PATH = ./cmd/server
GO = go
GOFLAGS = -v
DOCKER_COMPOSE = docker-compose

# Colors for output
GREEN = \033[0;32m
YELLOW = \033[0;33m
RED = \033[0;31m
NC = \033[0m # No Color

# Default target
.DEFAULT_GOAL := help

## help: Display this help message
help:
	@echo "Available commands:"
	@awk 'BEGIN {FS = ":.*##"; printf "\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  ${GREEN}%-15s${NC} %s\n", $$1, $$2 } /^##@/ { printf "\n${YELLOW}%s${NC}\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Development

## run: Run the application
run:
	@echo "${GREEN}Running application...${NC}"
	$(GO) run $(MAIN_PATH)/main.go

## dev: Run with hot reload (requires air)
dev:
	@if command -v air >/dev/null 2>&1; then \
		echo "${GREEN}Starting development server with hot reload...${NC}"; \
		air; \
	else \
		echo "${RED}Air not installed. Installing...${NC}"; \
		go install github.com/cosmtrek/air@latest; \
		air init; \
		air; \
	fi

## test: Run tests
test:
	@echo "${GREEN}Running tests...${NC}"
	$(GO) test -v -race -cover ./...

## test-coverage: Run tests with coverage report
test-coverage:
	@echo "${GREEN}Running tests with coverage...${NC}"
	$(GO) test -v -race -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "${GREEN}Coverage report generated: coverage.html${NC}"

##@ Build

## build: Build the application
build:
	@echo "${GREEN}Building $(APP_NAME)...${NC}"
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 $(GO) build $(GOFLAGS) -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)
	@echo "${GREEN}Build complete: $(BUILD_DIR)/$(APP_NAME)${NC}"

## build-docker: Build Docker image
build-docker:
	@echo "${GREEN}Building Docker image...${NC}"
	docker build -t $(APP_NAME):latest .

##@ Database

## migrate-up: Run database migrations up
migrate-up:
	@echo "${GREEN}Running migrations up...${NC}"
	@if command -v migrate >/dev/null 2>&1; then \
		migrate -path migrations -database "postgres://authuser:authpass@localhost:5432/authdb?sslmode=disable" up; \
	else \
		echo "${RED}migrate not installed. Please install: https://github.com/golang-migrate/migrate${NC}"; \
	fi

## migrate-down: Run database migrations down
migrate-down:
	@echo "${YELLOW}Running migrations down...${NC}"
	@if command -v migrate >/dev/null 2>&1; then \
		migrate -path migrations -database "postgres://authuser:authpass@localhost:5432/authdb?sslmode=disable" down; \
	else \
		echo "${RED}migrate not installed. Please install: https://github.com/golang-migrate/migrate${NC}"; \
	fi

## migrate-create: Create new migration
migrate-create:
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir migrations -seq $$name

##@ Docker

## docker-up: Start all services with Docker Compose
docker-up:
	@echo "${GREEN}Starting Docker services...${NC}"
	$(DOCKER_COMPOSE) up -d
	@echo "${GREEN}Services started. Waiting for database...${NC}"
	@sleep 5
	@make migrate-up

## docker-down: Stop all services
docker-down:
	@echo "${YELLOW}Stopping Docker services...${NC}"
	$(DOCKER_COMPOSE) down

## docker-logs: View Docker logs
docker-logs:
	$(DOCKER_COMPOSE) logs -f

## docker-clean: Remove all containers and volumes
docker-clean:
	@echo "${RED}Removing all containers and volumes...${NC}"
	$(DOCKER_COMPOSE) down -v

##@ Dependencies

## deps: Download dependencies
deps:
	@echo "${GREEN}Downloading dependencies...${NC}"
	$(GO) mod download
	$(GO) mod tidy

## deps-update: Update dependencies
deps-update:
	@echo "${GREEN}Updating dependencies...${NC}"
	$(GO) get -u ./...
	$(GO) mod tidy

##@ Utilities

## clean: Clean build artifacts
clean:
	@echo "${YELLOW}Cleaning...${NC}"
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html
	@$(GO) clean
	@echo "${GREEN}Clean complete${NC}"

## lint: Run linter
lint:
	@echo "${GREEN}Running linter...${NC}"
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "${RED}golangci-lint not installed. Installing...${NC}"; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
		golangci-lint run ./...; \
	fi

## fmt: Format code
fmt:
	@echo "${GREEN}Formatting code...${NC}"
	$(GO) fmt ./...
	@echo "${GREEN}Formatting complete${NC}"

## sec: Run security scan
sec:
	@echo "${GREEN}Running security scan...${NC}"
	@if command -v gosec >/dev/null 2>&1; then \
		gosec ./...; \
	else \
		echo "${RED}gosec not installed. Installing...${NC}"; \
		go install github.com/securego/gosec/v2/cmd/gosec@latest; \
		gosec ./...; \
	fi

##@ Seeds and Examples

## seed: Seed database with test data
seed:
	@echo "${GREEN}Seeding database...${NC}"
	$(GO) run scripts/seed.go

## generate-keys: Generate JWT and encryption keys
generate-keys:
	@echo "${GREEN}Generating keys...${NC}"
	@openssl rand -base64 32 | tr -d '\n' > jwt.key
	@echo "JWT key generated: jwt.key"
	@openssl rand -base64 32 | tr -d '\n' > encryption.key
	@echo "Encryption key generated: encryption.key"