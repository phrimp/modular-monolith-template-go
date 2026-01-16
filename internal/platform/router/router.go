package router

import (
	"modular-monolith-template/internal/platform/registry"
	httpUtil "modular-monolith-template/internal/shared/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Setup creates and configures the HTTP router
func Setup(reg *registry.Registry, logger *zap.Logger, allowedOrigins []string) *gin.Engine {
	// Set gin mode
	if reg == nil {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create router
	router := gin.New()

	// Global middleware
	router.Use(httpUtil.RequestID())
	router.Use(httpUtil.Recovery(logger))
	router.Use(httpUtil.Logger(logger))
	router.Use(httpUtil.CORS(allowedOrigins))

	// Health check endpoint (no prefix)
	router.GET("/health", healthCheckHandler(reg, logger))

	// Root endpoint
	router.GET("/", rootHandler)

	// Register module routes (will be under /api/v1/{module_name})
	if reg != nil {
		reg.RegisterAllRoutes(router)
	}

	return router
}

// healthCheckHandler handles health check requests
func healthCheckHandler(reg *registry.Registry, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		if reg == nil {
			c.JSON(200, gin.H{
				"status":  "ok",
				"service": "smartsolarcore",
			})
			return
		}

		// Check module health
		if err := reg.HealthCheck(c.Request.Context()); err != nil {
			logger.Error("Health check failed", zap.Error(err))
			c.JSON(503, gin.H{
				"status": "unhealthy",
				"error":  err.Error(),
			})
			return
		}

		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "smartsolarcore",
		})
	}
}

// rootHandler handles root requests
func rootHandler(c *gin.Context) {
	c.JSON(200, gin.H{
		"service": "SmartSolarCore API",
		"version": "1.0.0",
		"status":  "running",
	})
}
