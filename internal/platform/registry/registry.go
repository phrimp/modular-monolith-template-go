package registry

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Registry manages all modules
// It's responsible for initializing modules, registering routes, and lifecycle management
type Registry struct {
	modules      []Module
	dependencies *Dependencies
	logger       *zap.Logger
}

// NewRegistry creates a new module registry
func NewRegistry(deps *Dependencies) *Registry {
	return &Registry{
		modules:      make([]Module, 0),
		dependencies: deps,
		logger:       deps.Logger.Named("registry"),
	}
}

// Register adds a module to the registry
// Modules should be registered in dependency order
func (r *Registry) Register(module Module) {
	r.modules = append(r.modules, module)
	r.logger.Info("Module registered", zap.String("module", module.Name()))
}

// InitializeAll initializes all registered modules
// This should be called during application startup
func (r *Registry) InitializeAll(ctx context.Context) error {
	r.logger.Info("Initializing modules", zap.Int("count", len(r.modules)))

	for _, module := range r.modules {
		r.logger.Info("Initializing module", zap.String("module", module.Name()))

		if err := module.Initialize(ctx, r.dependencies); err != nil {
			return fmt.Errorf("failed to initialize module %s: %w", module.Name(), err)
		}

		r.logger.Info("Module initialized", zap.String("module", module.Name()))
	}

	r.logger.Info("All modules initialized successfully")
	return nil
}

// RegisterAllRoutes registers HTTP routes for all modules
// Routes are prefixed with /api/v1/{module_name}
func (r *Registry) RegisterAllRoutes(router *gin.Engine) {
	r.logger.Info("Registering module routes")

	// Create base API group
	api := router.Group("/api/v1")

	for _, module := range r.modules {
		// Create module-specific group
		// e.g., /api/v1/iam, /api/v1/crm, /api/v1/billing
		moduleGroup := api.Group("/" + module.Name())

		// Let module register its routes
		module.RegisterRoutes(moduleGroup)

		r.logger.Info("Routes registered", zap.String("module", module.Name()))
	}

	r.logger.Info("All routes registered successfully")
}

// StartWorkers starts background workers for all modules
func (r *Registry) StartWorkers(ctx context.Context) error {
	r.logger.Info("Starting background workers")

	for _, module := range r.modules {
		if err := module.RegisterWorkers(ctx); err != nil {
			r.logger.Warn("Failed to start workers for module",
				zap.String("module", module.Name()),
				zap.Error(err),
			)
			// Continue with other modules
		}
	}

	r.logger.Info("Background workers started")
	return nil
}

// HealthCheck checks health of all modules
func (r *Registry) HealthCheck(ctx context.Context) error {
	for _, module := range r.modules {
		if err := module.Health(ctx); err != nil {
			return fmt.Errorf("module %s is unhealthy: %w", module.Name(), err)
		}
	}
	return nil
}

// ShutdownAll gracefully shuts down all modules
// This should be called during application shutdown
func (r *Registry) ShutdownAll(ctx context.Context) error {
	r.logger.Info("Shutting down modules")

	// Shutdown in reverse order
	for i := len(r.modules) - 1; i >= 0; i-- {
		module := r.modules[i]
		r.logger.Info("Shutting down module", zap.String("module", module.Name()))

		if err := module.Shutdown(ctx); err != nil {
			r.logger.Error("Failed to shutdown module",
				zap.String("module", module.Name()),
				zap.Error(err),
			)
			// Continue shutting down other modules
		}
	}

	r.logger.Info("All modules shut down")
	return nil
}

// GetModules returns all registered modules
func (r *Registry) GetModules() []Module {
	return r.modules
}

// GetModule returns a specific module by name
func (r *Registry) GetModule(name string) (Module, bool) {
	for _, module := range r.modules {
		if module.Name() == name {
			return module, true
		}
	}
	return nil, false
}
