.PHONY: test test-coverage test-integration benchmark lint clean run

# Variables
COVERAGE_FILE = coverage.out
COVERAGE_HTML = coverage.html

# Run all tests
test:
	@echo "Running unit tests..."
	go test ./... -v -race

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test ./... -coverprofile=$(COVERAGE_FILE) -covermode=atomic
	go tool cover -html=$(COVERAGE_FILE) -o $(COVERAGE_HTML)
	@echo "Coverage report generated: $(COVERAGE_HTML)"

# Run integration tests
test-integration:
	@echo "Running integration tests..."
	go test ./test/integration/... -tags=integration -v

# Run benchmarks
benchmark:
	@echo "Running benchmarks..."
	go test -bench=. -benchmem ./...

# Run linter (requires golangci-lint)
lint:
	@echo "Running linter..."
	@which golangci-lint > /dev/null || (echo "golangci-lint not installed. Run: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest" && exit 1)
	golangci-lint run

# Generate mocks (requires mockgen)
mock-gen:
	@echo "Generating mocks..."
	@which mockgen > /dev/null || (echo "mockgen not installed. Run: go install github.com/golang/mock/mockgen@latest" && exit 1)
	mockgen -source=internal/repository/interfaces.go -destination=internal/mocks/repository.go -package=mocks

# Clean build artifacts
clean:
	@echo "Cleaning..."
	go clean
	rm -f $(COVERAGE_FILE) $(COVERAGE_HTML)
	rm -f cmd/api/api

# Build the application
build:
	@echo "Building..."
	go build -o cmd/api/api cmd/api/main.go

# Run the application
run: build
	@echo "Running application..."
	./cmd/api/api

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Run all checks
check: lint test

# Watch for changes and run tests (requires entr)
watch:
	@which entr > /dev/null || (echo "entr not installed. Install it with your package manager" && exit 1)
	find . -name "*.go" | entr -c go test ./...

# Show test coverage in terminal
cover-report:
	@echo "Test coverage report:"
	@go test ./... -coverprofile=$(COVERAGE_FILE) -covermode=atomic > /dev/null 2>&1
	@go tool cover -func=$(COVERAGE_FILE) | grep -E '^total:|orderprocessing/'
	@rm -f $(COVERAGE_FILE)