# Go Micros Market - User Service Makefile
# Learning: Makefiles provide convenient command shortcuts

.PHONY: help build run test test-coverage lint clean docker-build docker-run migrate

# Default target
help:
	@echo "Available commands:"
	@echo "  make build          - Build the application"
	@echo "  make run            - Run the application"
	@echo "  make test           - Run all tests"
	@echo "  make test-coverage  - Run tests with coverage report"
	@echo "  make lint           - Run linter"
	@echo "  make clean          - Clean build artifacts"
	@echo "  make docker-build   - Build Docker image"
	@echo "  make docker-run     - Run in Docker container"
	@echo "  make dev            - Run with live reload (requires air)"

# Build the application
build:
	@echo "Building user-service..."
	@go build -o bin/user-service cmd/api/main.go
	@echo "Build complete: bin/user-service"

# Run the application
run:
	@echo "Starting user-service..."
	@go run cmd/api/main.go

# Run with live reload (requires air)
dev:
	@echo "Starting user-service with live reload..."
	@air

# Run all tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run tests for specific package
test-domain:
	@go test -v ./internal/domain/...

test-repo:
	@go test -v ./internal/repository/...

test-service:
	@go test -v ./internal/service/...

test-handler:
	@go test -v ./internal/handler/...

# Run linter
lint:
	@echo "Running linter..."
	@golangci-lint run

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -rf tmp/
	@rm -f coverage.out coverage.html
	@echo "Clean complete"

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	@docker build -t user-service:latest .
	@echo "Docker image built: user-service:latest"

# Run in Docker
docker-run:
	@echo "Running in Docker..."
	@docker run -p 8081:8081 --env-file .env user-service:latest

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies updated"

# Database commands (requires running PostgreSQL)
db-migrate:
	@echo "Running migrations..."
	@psql $(shell grep DB_HOST .env | cut -d '=' -f2) -U $(shell grep DB_USER .env | cut -d '=' -f2) -d $(shell grep DB_NAME .env | cut -d '=' -f2) -f migrations/001_create_users_table.sql

# Quick development setup
setup:
	@echo "Setting up development environment..."
	@cp env.example .env
	@echo "Created .env file"
	@go mod download
	@echo "Downloaded dependencies"
	@echo "Setup complete! Edit .env if needed, then run 'make run'"

# Run all quality checks
check: lint test
	@echo "All checks passed!"

