.PHONY: help build run test clean docker-build docker-up docker-down migrate

# Default target
help:
	@echo "Available commands:"
	@echo "  build         - Build the Go application"
	@echo "  run           - Run the application locally"
	@echo "  test          - Run tests"
	@echo "  clean         - Clean build artifacts"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-up     - Start services with docker-compose"
	@echo "  docker-down   - Stop services with docker-compose"
	@echo "  migrate       - Run database migrations"

# Build the application
build:
	go build -o bin/financial-system ./cmd/main.go

# Run the application locally
run:
	go run ./cmd/main.go

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -rf bin/
	go clean

# Build Docker image
docker-build:
	docker build -t financial-system .

# Start services with docker-compose
docker-up:
	docker-compose up -d

# Stop services with docker-compose
docker-down:
	docker-compose down

# View logs
logs:
	docker-compose logs -f

# Run database migrations
migrate:
	docker-compose exec app ./main

# Check application health
health:
	curl -f http://localhost:8080/healthz

# Install dependencies
deps:
	go mod download
	go mod tidy

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Generate mock files (if using mockgen)
mocks:
	mockgen -source=internal/services/auth_service.go -destination=internal/mocks/mock_auth_service.go
	mockgen -source=internal/services/user_service.go -destination=internal/mocks/mock_user_service.go
	mockgen -source=internal/services/balance_service.go -destination=internal/mocks/mock_balance_service.go
	mockgen -source=internal/services/transaction_service.go -destination=internal/mocks/mock_transaction_service.go

# Development setup
dev-setup: deps fmt lint test
	@echo "Development environment setup complete!"

# Production build
prod-build: clean
	CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o bin/financial-system ./cmd/main.go 