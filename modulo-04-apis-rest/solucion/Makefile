.PHONY: help run build test clean lint fmt deps dev

# Variables
APP_NAME = task-api
BUILD_DIR = ./build
MAIN_PATH = ./cmd/api
GO = go
GOFLAGS = -v

# Help command
help:
	@echo "Available commands:"
	@echo "  make run       - Run the application"
	@echo "  make build     - Build the application"
	@echo "  make test      - Run tests"
	@echo "  make clean     - Clean build artifacts"
	@echo "  make lint      - Run linter"
	@echo "  make fmt       - Format code"
	@echo "  make deps      - Download dependencies"
	@echo "  make dev       - Run with hot reload"

# Run the application
run:
	$(GO) run $(MAIN_PATH)/main.go

# Build the application
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)
	@echo "Build complete: $(BUILD_DIR)/$(APP_NAME)"

# Run tests
test:
	@echo "Running tests..."
	$(GO) test -v -race -cover ./...

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@$(GO) clean
	@echo "Clean complete"

# Run linter
lint:
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not installed. Installing..."; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
		golangci-lint run ./...; \
	fi

# Format code
fmt:
	@echo "Formatting code..."
	$(GO) fmt ./...
	@echo "Formatting complete"

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GO) mod download
	$(GO) mod tidy
	@echo "Dependencies downloaded"

# Development mode with hot reload
dev:
	@if command -v air >/dev/null 2>&1; then \
		air; \
	else \
		echo "Air not installed. Installing..."; \
		go install github.com/cosmtrek/air@latest; \
		air init; \
		air; \
	fi

# Docker commands
docker-build:
	docker build -t $(APP_NAME):latest .

docker-run:
	docker run -p 8080:8080 --env-file .env $(APP_NAME):latest

# Generate mocks
mocks:
	@echo "Generating mocks..."
	@if command -v mockgen >/dev/null 2>&1; then \
		mockgen -source=internal/repository/interfaces.go -destination=internal/mocks/repository_mocks.go -package=mocks; \
	else \
		echo "mockgen not installed. Installing..."; \
		go install github.com/golang/mock/mockgen@latest; \
		mockgen -source=internal/repository/interfaces.go -destination=internal/mocks/repository_mocks.go -package=mocks; \
	fi

# Database migrations (placeholder)
migrate-up:
	@echo "Running migrations up..."
	# Add migration command here

migrate-down:
	@echo "Running migrations down..."
	# Add migration command here

# API documentation
docs:
	@echo "Generating API documentation..."
	@if command -v swag >/dev/null 2>&1; then \
		swag init -g $(MAIN_PATH)/main.go -o ./docs; \
	else \
		echo "swag not installed. Installing..."; \
		go install github.com/swaggo/swag/cmd/swag@latest; \
		swag init -g $(MAIN_PATH)/main.go -o ./docs; \
	fi