# Custom HTTP Server Makefile

.PHONY: help build run test clean lint fmt deps

# Default target
help:
	@echo "Available targets:"
	@echo "  build    - Build the HTTP server binary"
	@echo "  run      - Run the HTTP server"
	@echo "  test     - Run all tests"
	@echo "  clean    - Clean build artifacts"
	@echo "  lint     - Run linter"
	@echo "  fmt      - Format code"
	@echo "  deps     - Install dependencies"
	@echo "  debug    - Run TCP listener for debugging"

# Build the HTTP server
build:
	@echo "Building HTTP server..."
	@go build -o bin/httpserver cmd/httpserver/main.go
	@echo "Build complete: bin/httpserver"

# Run the HTTP server
run: build
	@echo "Starting HTTP server on port 42069..."
	@./bin/httpserver

# Run all tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@echo "Clean complete"

# Run linter
lint:
	@echo "Running linter..."
	@go vet ./...
	@golangci-lint run

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Install dependencies
deps:
	@echo "Installing dependencies..."
	@go mod tidy
	@go mod download

# Run TCP listener for debugging
debug:
	@echo "Starting TCP listener for debugging..."
	@go run cmd/tcplistener/main.go

# Install development tools
install-tools:
	@echo "Installing development tools..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Development setup
setup: deps install-tools
	@echo "Development setup complete!"
