.PHONY: build test clean install help

# Binary name
BINARY_NAME=terraform-importer-crowdstrike
VERSION=1.0.0

# Build variables
BUILD_DIR=dist
GO=go
GOFLAGS=-v
LDFLAGS=-ldflags "-X main.version=$(VERSION)"

help: ## Display this help screen
	@grep -h -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

build: ## Build the binary
	@echo "Building $(BINARY_NAME)..."
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BINARY_NAME) .
	@echo "✓ Binary built: $(BINARY_NAME)"

install: ## Install the binary to GOPATH/bin
	@echo "Installing $(BINARY_NAME)..."
	$(GO) install $(GOFLAGS) $(LDFLAGS) .
	@echo "✓ Installed to $(shell go env GOPATH)/bin/$(BINARY_NAME)"

test: ## Run tests
	@echo "Running tests..."
	$(GO) test -v ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	$(GO) test -v -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "✓ Coverage report: coverage.html"

lint: ## Run linter
	@echo "Running golangci-lint..."
	golangci-lint run ./...

fmt: ## Format code
	@echo "Formatting code..."
	$(GO) fmt ./...
	goimports -w .

vet: ## Run go vet
	@echo "Running go vet..."
	$(GO) vet ./...

mod-download: ## Download dependencies
	@echo "Downloading dependencies..."
	$(GO) mod download

mod-tidy: ## Tidy go.mod
	@echo "Tidying go.mod..."
	$(GO) mod tidy

mod-verify: ## Verify dependencies
	@echo "Verifying dependencies..."
	$(GO) mod verify

clean: ## Clean build artifacts
	@echo "Cleaning..."
	rm -f $(BINARY_NAME)
	rm -rf $(BUILD_DIR)
	rm -rf generated/
	rm -f coverage.out coverage.html
	@echo "✓ Cleaned"

run: build ## Build and run with example flags
	@echo "Running $(BINARY_NAME)..."
	./$(BINARY_NAME) list

release: clean ## Build release binaries for multiple platforms
	@echo "Building release binaries..."
	mkdir -p $(BUILD_DIR)
	GOOS=darwin GOARCH=amd64 $(GO) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 $(GO) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 .
	GOOS=linux GOARCH=amd64 $(GO) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 .
	GOOS=linux GOARCH=arm64 $(GO) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 .
	GOOS=windows GOARCH=amd64 $(GO) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe .
	@echo "✓ Release binaries built in $(BUILD_DIR)/"

all: clean mod-tidy fmt vet test build ## Run all checks and build

.DEFAULT_GOAL := help

