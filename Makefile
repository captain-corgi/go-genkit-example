.PHONY: help build build-all run run-chat clean test deps genkit-ui genkit-chat-ui install-genkit fmt vet lint check commit

# Default target
.DEFAULT_GOAL := help

# Binary names
BINARY_NAME=genkit-example
CHAT_BINARY_NAME=genkit-chat
BIN_DIR=bin

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=$(GOCMD) fmt
GOVET=$(GOCMD) vet

# Main source files
MAIN_SRC=main.go
CHAT_SRC=cmd/chat/main.go

## help: Display this help message
help:
	@echo "Available targets:"
	@echo ""
	@grep -E '^##' $(MAKEFILE_LIST) | sed 's/##//' | column -t -s ':'

## build: Build the main application
build:
	@echo "Building main application..."
	@mkdir -p $(BIN_DIR)
	$(GOBUILD) -o $(BIN_DIR)/$(BINARY_NAME) -v $(MAIN_SRC)
	@echo "✓ Built $(BIN_DIR)/$(BINARY_NAME)"

## build-chat: Build the chat application
build-chat:
	@echo "Building chat application..."
	@mkdir -p $(BIN_DIR)
	$(GOBUILD) -o $(BIN_DIR)/$(CHAT_BINARY_NAME) -v $(CHAT_SRC)
	@echo "✓ Built $(BIN_DIR)/$(CHAT_BINARY_NAME)"

## build-all: Build all applications
build-all: build build-chat
	@echo "✓ All applications built successfully"

## run: Run the main application
run:
	@echo "Running main application..."
	$(GOCMD) run $(MAIN_SRC)

## run-chat: Run the chat application
run-chat:
	@echo "Running chat application..."
	$(GOCMD) run $(CHAT_SRC)

## genkit-ui: Start main application with Genkit Developer UI
genkit-ui:
	@echo "Starting Genkit Developer UI for main application..."
	@echo "Visit the URL shown below to access the UI"
	genkit start -- go run $(MAIN_SRC)

## genkit-chat-ui: Start chat application with Genkit Developer UI
genkit-chat-ui:
	@echo "Starting Genkit Developer UI for chat application..."
	@echo "Visit the URL shown below to access the UI"
	genkit start -- go run $(CHAT_SRC)

## clean: Remove build artifacts and cache
clean:
	@echo "Cleaning build artifacts..."
	$(GOCLEAN)
	rm -rf $(BIN_DIR)
	rm -rf .genkit
	@echo "✓ Clean complete"

## test: Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

## test-coverage: Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "✓ Coverage report generated: coverage.html"

## deps: Download and tidy dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOGET) -v ./...
	$(GOMOD) tidy
	@echo "✓ Dependencies updated"

## install-genkit: Install Genkit CLI
install-genkit:
	@echo "Installing Genkit CLI..."
	@curl -sL cli.genkit.dev | bash
	@echo "✓ Genkit CLI installed"

## fmt: Format Go code
fmt:
	@echo "Formatting code..."
	$(GOFMT) ./...
	@echo "✓ Code formatted"

## vet: Run go vet
vet:
	@echo "Running go vet..."
	$(GOVET) ./...
	@echo "✓ Vet complete"

## lint: Run golangci-lint (requires golangci-lint installed)
lint:
	@echo "Running golangci-lint..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
		echo "✓ Lint complete"; \
	else \
		echo "⚠ golangci-lint not installed. Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

## check: Run all checks (fmt, vet, test)
check: fmt vet test
	@echo "✓ All checks passed"

## install: Build and install binaries to $GOPATH/bin
install:
	@echo "Installing binaries..."
	$(GOCMD) install ./...
	@echo "✓ Binaries installed to $$GOPATH/bin"

## dev: Quick development cycle (fmt, build-all, run)
dev: fmt build-all
	@echo "✓ Development build complete"

## commit: Pre-commit checks (fmt, vet, test, build-all)
commit: fmt vet test build-all
	@echo "✓ Pre-commit checks passed - ready to commit"

## docker-build: Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker build -t $(BINARY_NAME):latest .
	@echo "✓ Docker image built"

## docker-run: Run Docker container
docker-run:
	@echo "Running Docker container..."
	docker run --rm -e ANTHROPIC_API_KEY=$(ANTHROPIC_API_KEY) $(BINARY_NAME):latest

## env-example: Create .env.example file
env-example:
	@echo "Creating .env.example..."
	@echo "ANTHROPIC_API_KEY=your_api_key_here" > .env.example
	@echo "✓ .env.example created"

## version: Display Go and Genkit versions
version:
	@echo "Go version:"
	@$(GOCMD) version
	@echo ""
	@echo "Genkit CLI version:"
	@genkit --version 2>/dev/null || echo "Genkit CLI not installed"
	@echo ""
	@echo "Module info:"
	@$(GOCMD) list -m github.com/firebase/genkit/go

## init: Initialize project (install genkit, download deps)
init: install-genkit deps
	@echo "✓ Project initialized"
