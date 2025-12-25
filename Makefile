.PHONY: all build test test-verbose clean run-stdio run-http run-codemode install deps lint fmt vet check help

# Build variables
BINARY_NAME=codemode-sqlite-mcp
BUILD_DIR=bin
GO=go
GOFLAGS=-v

# Default database path
DB_PATH=./test.db

# Default port for HTTP mode
HTTP_PORT=8084

all: deps build test

## Build commands
build: ## Build the binary
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) .

build-linux: ## Build for Linux
	@echo "Building $(BINARY_NAME) for Linux..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 $(GO) build $(GOFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 .

build-darwin: ## Build for macOS
	@echo "Building $(BINARY_NAME) for macOS..."
	@mkdir -p $(BUILD_DIR)
	GOOS=darwin GOARCH=amd64 $(GO) build $(GOFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 $(GO) build $(GOFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 .

install: build ## Install the binary to $GOPATH/bin
	@echo "Installing $(BINARY_NAME)..."
	$(GO) install .

## Dependency commands
deps: ## Download dependencies
	@echo "Downloading dependencies..."
	$(GO) mod download
	$(GO) mod tidy

deps-update: ## Update dependencies
	@echo "Updating dependencies..."
	$(GO) get -u ./...
	$(GO) mod tidy

## Test commands
test: ## Run tests
	@echo "Running tests..."
	$(GO) test ./... -cover

test-verbose: ## Run tests with verbose output
	@echo "Running tests (verbose)..."
	$(GO) test ./... -v -cover

test-race: ## Run tests with race detector
	@echo "Running tests with race detector..."
	$(GO) test ./... -race -cover

test-coverage: ## Run tests and generate coverage report
	@echo "Generating coverage report..."
	$(GO) test ./... -coverprofile=coverage.out
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-pkg: ## Run tests for a specific package (usage: make test-pkg PKG=./pkg/executor)
	@echo "Running tests for $(PKG)..."
	$(GO) test $(PKG) -v -cover

## Run commands
run-stdio: build ## Run in STDIO mode (for MCP clients like Claude Desktop)
	@echo "Starting in STDIO mode..."
	./$(BUILD_DIR)/$(BINARY_NAME) --mode=stdio --db=$(DB_PATH)

run-http: build ## Run in HTTP mode
	@echo "Starting HTTP server on port $(HTTP_PORT)..."
	./$(BUILD_DIR)/$(BINARY_NAME) --mode=http --db=$(DB_PATH) --port=$(HTTP_PORT)

run-codemode: build ## Run in codemode (requires ANTHROPIC_API_KEY)
ifndef ANTHROPIC_API_KEY
	$(error ANTHROPIC_API_KEY is not set. Export it or pass it: make run-codemode ANTHROPIC_API_KEY=your-key)
endif
	@echo "Starting codemode agent..."
	./$(BUILD_DIR)/$(BINARY_NAME) --mode=codemode --db=$(DB_PATH) --api-key=$(ANTHROPIC_API_KEY)

## Code quality commands
fmt: ## Format code
	@echo "Formatting code..."
	$(GO) fmt ./...

vet: ## Run go vet
	@echo "Running go vet..."
	$(GO) vet ./...

lint: ## Run golangci-lint (requires golangci-lint installed)
	@echo "Running linter..."
	golangci-lint run ./...

check: fmt vet ## Run all code quality checks
	@echo "All checks passed!"

## Cleanup commands
clean: ## Remove build artifacts
	@echo "Cleaning up..."
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html
	rm -f test.db

clean-all: clean ## Remove all generated files including dependencies
	$(GO) clean -cache -testcache

## Database commands
db-init: build ## Initialize a test database with sample data
	@echo "Initializing test database..."
	./$(BUILD_DIR)/$(BINARY_NAME) --mode=init-db --db=$(DB_PATH)

db-reset: ## Reset the test database
	@echo "Resetting test database..."
	rm -f $(DB_PATH)
	$(MAKE) db-init

## MCP testing commands
test-mcp-list: build ## Test MCP tools/list endpoint (HTTP mode)
	@echo "Testing tools/list..."
	curl -X POST http://localhost:$(HTTP_PORT)/mcp \
		-H "Content-Type: application/json" \
		-d '{"jsonrpc":"2.0","method":"tools/list","id":1}'

test-mcp-call: build ## Test MCP tools/call endpoint (HTTP mode)
	@echo "Testing tools/call (list_tables)..."
	curl -X POST http://localhost:$(HTTP_PORT)/mcp \
		-H "Content-Type: application/json" \
		-d '{"jsonrpc":"2.0","method":"tools/call","params":{"name":"list_tables","arguments":{}},"id":2}'

## Development helpers
dev: deps fmt vet test build ## Full development build cycle
	@echo "Development build complete!"

watch: ## Watch for changes and rebuild (requires entr)
	@echo "Watching for changes..."
	find . -name "*.go" | entr -r make build

## Help
help: ## Display this help
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'
