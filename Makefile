# Limitless CLI Makefile

.PHONY: build clean test install dev run help

# Build variables
BINARY_NAME=limitless
VERSION=1.0.0
BUILD_DIR=build

# Go build flags
LDFLAGS=-ldflags "-X limitless-cli/internal/cmd.Version=$(VERSION)"

## help: Show this help message
help:
	@echo "🚀 Limitless CLI Development Commands"
	@echo
	@echo "Available commands:"
	@sed -n 's/^##//p' Makefile | column -t -s ':' | sed -e 's/^/ /'

## build: Build the binary
build:
	@echo "🔨 Building $(BINARY_NAME)..."
	@go mod tidy
	@go build $(LDFLAGS) -o $(BINARY_NAME) .
	@echo "✅ Build complete: ./$(BINARY_NAME)"

## clean: Clean build artifacts
clean:
	@echo "🧹 Cleaning..."
	@rm -f $(BINARY_NAME)
	@rm -rf $(BUILD_DIR)
	@echo "✅ Clean complete"

## test: Run tests
test:
	@echo "🧪 Running tests..."
	@go test -v ./...
	@echo "✅ Tests complete"

## install: Install binary to /usr/local/bin
install: build
	@echo "📦 Installing $(BINARY_NAME) to /usr/local/bin..."
	@sudo cp $(BINARY_NAME) /usr/local/bin/
	@echo "✅ Installation complete"

## dev: Build and run with demo
dev: build
	@echo "🚀 Running demo..."
	@./demo.sh

## run: Build and run with arguments (usage: make run ARGS="search test")
run: build
	@echo "🏃 Running $(BINARY_NAME) $(ARGS)..."
	@./$(BINARY_NAME) $(ARGS)

## fmt: Format code
fmt:
	@echo "📝 Formatting code..."
	@go fmt ./...
	@echo "✅ Format complete"

## lint: Lint code (requires golangci-lint)
lint:
	@echo "🔍 Linting code..."
	@golangci-lint run
	@echo "✅ Lint complete"

## deps: Download dependencies
deps:
	@echo "📦 Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "✅ Dependencies updated"

## release: Build for multiple platforms
release: clean
	@echo "🚢 Building release binaries..."
	@mkdir -p $(BUILD_DIR)
	@GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 .
	@GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 .
	@GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 .
	@GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe .
	@echo "✅ Release binaries built in $(BUILD_DIR)/"

## size: Show binary size
size: build
	@echo "📊 Binary size:"
	@ls -lh $(BINARY_NAME) | awk '{print $$5 " " $$9}'

# Default target
all: build
