.PHONY: help build test run clean docker-up docker-down migrate-create migrate-up migrate-down seed lint

# Default target
.DEFAULT_GOAL := help

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

# Development
install: ## Install dependencies
	go mod download
	go mod tidy

build: ## Build the API binary
	@echo "Building ModularMonolith API..."
	go build -o bin/modular-monolith-template-api ./cmd/api

run: ## Run the API server locally
	@echo "Starting ModularMonolith API..."
	go run ./cmd/api

dev: ## Run with auto-reload (requires air: go install github.com/cosmtrek/air@latest)
	air

# Testing
test: ## Run all tests
	@echo "Running tests..."
	go test -v -race -coverprofile=coverage.out ./...

test-coverage: test ## Run tests and show coverage report
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Code Quality
lint: ## Run linters (requires golangci-lint)
	@echo "Running linters..."
	golangci-lint run --timeout 5m

fmt: ## Format code
	@echo "Formatting code..."
	go fmt ./...
	gofmt -s -w .

vet: ## Run go vet
	@echo "Running go vet..."
	go vet ./...

# Docker
docker-up: ## Start local infrastructure (PostgreSQL, TimescaleDB, Redis)
	@echo "Starting Docker containers..."
	docker-compose up -d
	@echo "Waiting for databases to be ready..."
	@sleep 5
	@echo "Infrastructure ready!"

docker-down: ## Stop local infrastructure
	@echo "Stopping Docker containers..."
	docker-compose down

docker-logs: ## Show Docker container logs
	docker-compose logs -f

docker-clean: docker-down ## Stop and remove all containers and volumes
	docker-compose down -v

# Database Migrations
migrate-create: ## Create a new migration (usage: make migrate-create name=add_users_table)
	@if [ -z "$(name)" ]; then \
		echo "Error: name parameter is required. Usage: make migrate-create name=your_migration_name"; \
		exit 1; \
	fi
	@echo "Creating migration: $(name)"
	@mkdir -p migrations
	@timestamp=$$(date +%Y%m%d%H%M%S); \
	echo "-- Migration: $(name)" > migrations/$${timestamp}_$(name).up.sql; \
	echo "-- Add your UP migration SQL here" >> migrations/$${timestamp}_$(name).up.sql; \
	echo "" >> migrations/$${timestamp}_$(name).up.sql; \
	echo "-- Migration: $(name)" > migrations/$${timestamp}_$(name).down.sql; \
	echo "-- Add your DOWN migration SQL here" >> migrations/$${timestamp}_$(name).down.sql; \
	echo "Created migrations/$${timestamp}_$(name).up.sql"; \
	echo "Created migrations/$${timestamp}_$(name).down.sql"

migrate-up: ## Run database migrations
	@echo "Running migrations..."
	@for file in migrations/*.up.sql; do \
		if [ -f "$$file" ]; then \
			echo "Applying $$file..."; \
			PGPASSWORD=dev123 psql -h localhost -U monolith -d ops_db -f $$file; \
		fi \
	done
	@echo "Migrations complete!"

migrate-down: ## Rollback last migration
	@echo "Rolling back last migration..."
	@file=$$(ls -r migrations/*.down.sql | head -n 1); \
	if [ -f "$$file" ]; then \
		echo "Reverting $$file..."; \
		PGPASSWORD=dev123 psql -h localhost -U monolith -d ops_db -f $$file; \
	fi

migrate-status: ## Show migration status
	@echo "Applied migrations:"
	@PGPASSWORD=dev123 psql -h localhost -U monolith -d ops_db -c "SELECT * FROM schema_migrations ORDER BY version;" 2>/dev/null || echo "No migrations table found"

# Database
db-reset: docker-down docker-up migrate-up seed ## Reset database (WARNING: destroys all data)
	@echo "Database reset complete!"

seed: ## Seed database with test data
	@echo "Seeding database..."
	@PGPASSWORD=dev123 psql -h localhost -U monolith -d ops_db -f scripts/seed.sql
	@echo "Seed complete!"

db-shell: ## Open PostgreSQL shell
	PGPASSWORD=dev123 psql -h localhost -U monolith -d ops_db

# Docker Build
docker-build: ## Build Docker image for API
	@echo "Building Docker image..."
	docker build -t modular-monolith-template-api:latest -f deployments/docker/Dockerfile.api .

docker-run: ## Run Docker container locally
	docker run -p 8080:8080 \
		--network modular-monolith-template-network \
		--env-file .env \
		modular-monolith-template-api:latest

# Cleanup
clean: ## Clean build artifacts
	@echo "Cleaning..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	go clean

clean-all: clean docker-clean ## Clean everything including Docker volumes
	@echo "All clean!"

# Development helpers
install-tools: ## Install development tools
	@echo "Installing development tools..."
	go install github.com/cosmtrek/air@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "Tools installed!"

setup: install docker-up migrate-up seed ## Complete setup for new developers
	@echo ""
	@echo "✅ Setup complete!"
	@echo ""
	@echo "Next steps:"
	@echo "  1. Copy .env.example to .env and configure"
	@echo "  2. Run 'make run' to start the API server"
	@echo "  3. API will be available at http://localhost:8080"
	@echo ""
