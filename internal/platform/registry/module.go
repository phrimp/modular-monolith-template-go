package registry

import (
	"context"

	"github.com/gin-gonic/gin"
)

// Module represents a pluggable business module
// Each module (IAM, CRM, Billing, etc.) implements this interface
type Module interface {
	// Name returns the module identifier (e.g., "iam", "crm", "billing")
	Name() string

	// Initialize sets up the module with shared dependencies
	// This is called once during application startup
	Initialize(ctx context.Context, deps *Dependencies) error

	// RegisterRoutes registers HTTP routes for this module
	// Routes are automatically prefixed with /api/v1/{module_name}
	RegisterRoutes(router *gin.RouterGroup)

	// RegisterWorkers registers background workers (optional)
	// Workers are goroutines that run in the background
	RegisterWorkers(ctx context.Context) error

	// Health checks module health
	// Returns error if module is unhealthy
	Health(ctx context.Context) error

	// Shutdown gracefully shuts down the module
	// This is called during application shutdown
	Shutdown(ctx context.Context) error
}
