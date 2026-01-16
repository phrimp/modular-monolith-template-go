# ModularMonolith - Essential Foundation Code

Complete foundational infrastructure for the ModularMonolith platform. This code must be in place before building any business modules (IAM, CRM, Billing, etc.).

## 📦 What's Included

### Configuration & Environment
- `go.mod` - Go module with all dependencies
- `.env.example` - Environment variables template
- `docker-compose.yml` - Local development infrastructure
- `Makefile` - Build and development automation

### Shared Utilities (`internal/shared/`)
- **config/** - Configuration management with validation
- **database/** - PostgreSQL, TimescaleDB, and Redis connections
- **logger/** - Structured logging with context support
- **errors/** - Standardized error handling with HTTP codes
- **validator/** - Request validation with readable error messages
- **cache/** - Redis caching layer
- **http/** - HTTP utilities (responses, requests, middleware)
- **crypto/** - Password hashing (bcrypt) and JWT management

### Platform Infrastructure (`internal/platform/`)
- **registry/** - Module registry and dependency injection
- **router/** - HTTP router setup with health checks
- **server/** - HTTP server with graceful shutdown

### Application Entry Point
- `cmd/api/main.go` - Main application that ties everything together

## 🚀 Quick Start

### 1. Setup Project

```bash
# Create project directory
mkdir -p modular-monolith-template
cd modular-monolith-template

# Copy all files from this artifact into the directory

# Initialize Git (optional)
git init
```

### 2. Install Dependencies

```bash
# Download Go dependencies
go mod download

# Install development tools
make install-tools
```

### 3. Start Local Infrastructure

```bash
# Start PostgreSQL, TimescaleDB, and Redis
make docker-up

# Wait for databases to be ready (automatic)
```

### 4. Configure Environment

```bash
# Copy environment template
cp .env.example .env

# Edit .env if needed (defaults work for local dev)
vim .env
```

### 5. Run Database Migrations

```bash
# Create IAM schema
make migrate-up
```

### 6. Run the Application

```bash
# Start the API server
make run

# Server starts at http://localhost:8080
# Health check: http://localhost:8080/health
```

## 📁 Project Structure

```
modular-monolith-template/
├── cmd/
│   └── api/
│       └── main.go                    # Application entry point
│
├── internal/
│   ├── shared/                        # Shared utilities
│   │   ├── config/
│   │   │   └── config.go              # Configuration management
│   │   ├── database/
│   │   │   ├── postgres.go            # PostgreSQL connection
│   │   │   ├── timescale.go           # TimescaleDB connection
│   │   │   └── redis.go               # Redis connection
│   │   ├── logger/
│   │   │   ├── logger.go              # Structured logging
│   │   │   └── context.go             # Context-aware logging
│   │   ├── errors/
│   │   │   ├── errors.go              # Custom error types
│   │   │   ├── codes.go               # Error codes
│   │   │   └── handler.go             # HTTP error handler
│   │   ├── validator/
│   │   │   └── validator.go           # Request validation
│   │   ├── cache/
│   │   │   └── redis_cache.go         # Caching layer
│   │   ├── http/
│   │   │   ├── response.go            # Standard responses
│   │   │   ├── request.go             # Request helpers
│   │   │   └── middleware.go          # Common middleware
│   │   └── crypto/
│   │       ├── hash.go                # Password hashing
│   │       └── jwt.go                 # JWT management
│   │
│   ├── platform/                      # Platform infrastructure
│   │   ├── registry/
│   │   │   ├── module.go              # Module interface
│   │   │   ├── dependencies.go        # Dependency container
│   │   │   └── registry.go            # Module registry
│   │   ├── router/
│   │   │   └── router.go              # HTTP router
│   │   └── server/
│   │       └── server.go              # HTTP server
│   │
│   └── modules/                       # Business modules (TO BE BUILT)
│       ├── iam/                       # Identity & Access Management
│       ├── crm/                       # Customer Relationship Management
│       ├── billing/                   # Invoicing & Payments
│       ├── energy/                    # Energy Data (read from ETL)
│       ├── analytics/                 # Business Analytics
│       └── notification/              # Email, SMS notifications
│
├── migrations/                        # SQL migrations
├── .env.example                       # Environment template
├── docker-compose.yml                 # Local infrastructure
├── go.mod                             # Go dependencies
├── go.sum                             # Dependency checksums
├── Makefile                           # Build automation
└── README.md                          # This file
```

## 🔧 Available Make Commands

### Development
```bash
make install         # Install dependencies
make run             # Run API server
make dev             # Run with auto-reload (requires air)
make test            # Run tests
make test-coverage   # Run tests with coverage report
```

### Docker
```bash
make docker-up       # Start local infrastructure
make docker-down     # Stop local infrastructure
make docker-logs     # Show container logs
make docker-clean    # Remove all containers and volumes
```

### Database
```bash
make migrate-create name=xxx   # Create new migration
make migrate-up                # Run migrations
make migrate-down              # Rollback last migration
make db-shell                  # Open PostgreSQL shell
make db-reset                  # Reset database (WARNING: destroys data)
```

### Code Quality
```bash
make lint            # Run linters
make fmt             # Format code
make vet             # Run go vet
```

### Cleanup
```bash
make clean           # Clean build artifacts
make clean-all       # Clean everything
```

## 🧪 Testing the Foundation

After running `make run`, test the endpoints:

```bash
# Health check
curl http://localhost:8080/health

# Root endpoint
curl http://localhost:8080/

# Expected responses:
# Health: {"status":"healthy","service":"modular-monolith-template"}
# Root: {"service":"ModularMonolith API","version":"1.0.0","status":"running"}
```

## 🏗️ Building Modules

To build a new module (e.g., IAM):

### 1. Create Module Structure

```bash
mkdir -p internal/modules/iam/{domain,repository,service,handler,dto}
```

### 2. Implement Module Interface

```go
// internal/modules/iam/module.go
package iam

import (
    "context"
    "github.com/gin-gonic/gin"
    "modular-monolith-template/internal/platform/registry"
)

type IAMModule struct {
    // dependencies
}

func NewModule() *IAMModule {
    return &IAMModule{}
}

func (m *IAMModule) Name() string {
    return "iam"
}

func (m *IAMModule) Initialize(ctx context.Context, deps *registry.Dependencies) error {
    // Initialize repositories, services, handlers
    return nil
}

func (m *IAMModule) RegisterRoutes(router *gin.RouterGroup) {
    // Register HTTP routes
    router.POST("/login", m.handleLogin)
}

func (m *IAMModule) RegisterWorkers(ctx context.Context) error {
    // Start background workers (optional)
    return nil
}

func (m *IAMModule) Health(ctx context.Context) error {
    // Check module health
    return nil
}

func (m *IAMModule) Shutdown(ctx context.Context) error {
    // Graceful shutdown
    return nil
}
```

### 3. Register Module in main.go

```go
// cmd/api/main.go
import "modular-monolith-template/internal/modules/iam"

// In main() function:
reg.Register(iam.NewModule())
```

### 4. Module Routes

Module routes are automatically prefixed with `/api/v1/{module_name}`:

```
IAM Module:
  POST   /api/v1/iam/login
  POST   /api/v1/iam/refresh
  GET    /api/v1/iam/users

CRM Module:
  GET    /api/v1/crm/customers
  POST   /api/v1/crm/customers
  GET    /api/v1/crm/contracts

Billing Module:
  GET    /api/v1/billing/invoices
  POST   /api/v1/billing/invoices/generate
```

## 🔒 Security Features

### Password Hashing
```go
import "modular-monolith-template/internal/shared/crypto"

// Hash password
hash, err := crypto.HashPassword("password123", 12)

// Verify password
err := crypto.VerifyPassword("password123", hash)
```

### JWT Tokens
```go
// Generate access token
token, err := deps.TokenManager.GenerateAccessToken(
    userID,
    email,
    []string{"sales_person"},
    []string{"customers.read", "customers.create"},
)

// Validate token
claims, err := deps.TokenManager.ValidateAccessToken(token)
```

### Error Handling
```go
import "modular-monolith-template/internal/shared/errors"

// Create errors
err := errors.NewNotFoundError("customer")
err := errors.NewUnauthorizedError("invalid credentials")
err := errors.NewValidationError("email is required")

// Handle errors in handlers
if err != nil {
    errors.HandleError(c, err, logger)
    return
}
```

### Caching
```go
// Set cache
err := deps.Cache.Set(ctx, "key", value, 5*time.Minute)

// Get cache
var result MyType
err := deps.Cache.Get(ctx, "key", &result)

// Check cache miss
if err == cache.ErrCacheMiss {
    // Key not found
}
```

## 📊 Logging

Structured logging with context:

```go
// Basic logging
logger.Info("User logged in",
    zap.String("user_id", userID),
    zap.String("email", email),
)

// Context-aware logging (includes request_id, user_id)
ctxLogger := logger.FromContext(ctx, baseLogger)
ctxLogger.Info("Processing request")

// In HTTP handlers (automatic request_id)
log := logger.FromContext(c.Request.Context(), deps.Logger)
log.Info("Creating customer")
```

## 🌐 HTTP Utilities

### Standard Responses
```go
import httpUtil "modular-monolith-template/internal/shared/http"

// Success response
httpUtil.Success(c, data)

// Created response
httpUtil.Created(c, newCustomer)

// Paginated response
httpUtil.Paginated(c, customers, total, limit, offset)

// No content
httpUtil.NoContent(c)
```

### Request Helpers
```go
// Get pagination params
limit, offset := httpUtil.GetPaginationParams(c)

// Get UUID parameter
customerID, err := httpUtil.GetUUIDParam(c, "id")

// Get query parameters
status := httpUtil.GetQueryString(c, "status", "active")
limit := httpUtil.GetQueryInt(c, "limit", 20)

// Bind JSON
var req CreateCustomerRequest
if err := httpUtil.BindJSON(c, &req); err != nil {
    return
}
```

## 🔄 Next Steps

1. **Build IAM Module** - User authentication and authorization
2. **Build CRM Module** - Customer and contract management
3. **Build Billing Module** - Invoice generation and payments
4. **Build Energy Module** - Read energy data from ETL pipeline
5. **Build Analytics Module** - Business reporting
6. **Build Notification Module** - Email and SMS

## 🐛 Troubleshooting

### Database Connection Issues
```bash
# Check if PostgreSQL is running
docker ps

# View PostgreSQL logs
docker logs modular-monolith-template-postgres

# Test connection manually
PGPASSWORD=dev123 psql -h localhost -U monolith -d ops_db
```

### Port Already in Use
```bash
# Find process using port 8080
lsof -i :8080

# Kill process
kill -9 <PID>
```

### Redis Connection Issues
```bash
# Test Redis connection
docker exec -it modular-monolith-template-redis redis-cli ping
# Should return: PONG
```

## 📝 Environment Variables

Key environment variables (see `.env.example` for all):

```bash
# Environment
ENVIRONMENT=development

# Server
PORT=8080

# Databases
DATABASE_URL=postgresql://monolith:dev123@localhost:5432/ops_db?sslmode=disable
TIMESCALE_URL=postgresql://monolith:dev123@localhost:5433/energy_db?sslmode=disable
REDIS_URL=redis://localhost:6379/0

# JWT
JWT_SECRET=your-super-secret-jwt-key-change-this-in-production
JWT_ACCESS_TOKEN_EXPIRY=1h
JWT_REFRESH_TOKEN_EXPIRY=168h

# Logging
LOG_LEVEL=info
LOG_FORMAT=json
```

## 🎯 Module Development Checklist

When building a new module:

- [ ] Create module directory structure
- [ ] Define domain entities
- [ ] Implement repository layer (data access)
- [ ] Implement service layer (business logic)
- [ ] Implement handler layer (HTTP endpoints)
- [ ] Define DTOs (request/response structures)
- [ ] Implement module interface
- [ ] Register module in main.go
- [ ] Write unit tests
- [ ] Write integration tests
- [ ] Update documentation

## 📚 Additional Resources

- [Gin Framework Documentation](https://gin-gonic.com/docs/)
- [GORM Documentation](https://gorm.io/docs/)
- [Zap Logger Documentation](https://pkg.go.dev/go.uber.org/zap)
- [JWT Best Practices](https://datatracker.ietf.org/doc/html/rfc8725)

## 🤝 Contributing

When contributing code:

1. Follow Go best practices and idioms
2. Write tests for new functionality
3. Run `make lint` and `make fmt` before committing
4. Update documentation as needed
5. Follow the existing code structure and patterns

---

**Ready to build modules!** Start with the IAM module for user authentication.
