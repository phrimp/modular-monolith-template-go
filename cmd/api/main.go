package main

import (
	"context"
	"fmt"
	"os"

	"modular-monolith-template/internal/platform/registry"
	"modular-monolith-template/internal/platform/router"
	"modular-monolith-template/internal/platform/server"
	"modular-monolith-template/internal/shared/config"
	"modular-monolith-template/internal/shared/database"
	"modular-monolith-template/internal/shared/logger"

	"go.uber.org/zap"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	log := logger.ForEnvironment(cfg.Environment)
	defer logger.Sync(log)

	log.Info("Starting ModularMonolith",
		zap.String("environment", cfg.Environment),
		zap.String("version", "1.0.0"),
	)

	// Initialize databases
	if err := initializeDatabases(cfg, log); err != nil {
		log.Fatal("Failed to initialize databases", zap.Error(err))
	}

	// Initialize Redis
	redisClient, err := database.NewRedis(database.RedisConfig{
		URL:         cfg.Redis.URL,
		MaxRetries:  cfg.Redis.MaxRetries,
		PoolSize:    cfg.Redis.PoolSize,
		PoolTimeout: cfg.Redis.PoolTimeout,
	})
	if err != nil {
		log.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	defer database.CloseRedis(redisClient)
	log.Info("Connected to Redis")

	// Initialize PostgreSQL (ops_db)
	db, err := initializePostgreSQL(cfg, log)
	if err != nil {
		log.Fatal("Failed to initialize PostgreSQL", zap.Error(err))
	}
	defer database.Close(db)
	log.Info("Connected to PostgreSQL (ops_db)")

	// Initialize TimescaleDB (energy_db)
	timescaleDB, err := initializeTimescaleDB(cfg, log)
	if err != nil {
		log.Fatal("Failed to initialize TimescaleDB", zap.Error(err))
	}
	defer database.Close(timescaleDB)
	log.Info("Connected to TimescaleDB (energy_db)")

	// Create dependencies container
	deps := registry.NewDependencies(cfg, db, timescaleDB, redisClient, log)

	// Create module registry
	reg := registry.NewRegistry(deps)

	// Register modules
	// TODO: Add module registrations here when modules are implemented
	// Example:
	// reg.Register(iam.NewModule())
	// reg.Register(crm.NewModule())
	// reg.Register(billing.NewModule())
	// reg.Register(energy.NewModule())
	// reg.Register(analytics.NewModule())
	// reg.Register(notification.NewModule())

	// Initialize all modules
	ctx := context.Background()
	if err := reg.InitializeAll(ctx); err != nil {
		log.Fatal("Failed to initialize modules", zap.Error(err))
	}

	// Start background workers
	if err := reg.StartWorkers(ctx); err != nil {
		log.Warn("Some workers failed to start", zap.Error(err))
	}

	// Setup HTTP router
	httpRouter := router.Setup(reg, log, cfg.CORS.AllowedOrigins)

	// Create and run server
	srv := server.New(httpRouter, server.Config{
		Port:            cfg.Server.Port,
		ReadTimeout:     cfg.Server.ReadTimeout,
		WriteTimeout:    cfg.Server.WriteTimeout,
		ShutdownTimeout: cfg.Server.ShutdownTimeout,
	}, log)

	log.Info("ModularMonolith API server starting", zap.String("port", cfg.Server.Port))
	log.Info("API available at", zap.String("url", fmt.Sprintf("http://localhost:%s", cfg.Server.Port)))
	log.Info("Health check at", zap.String("url", fmt.Sprintf("http://localhost:%s/health", cfg.Server.Port)))

	// Run server with graceful shutdown
	if err := srv.Run(cfg.Server.ShutdownTimeout); err != nil {
		log.Error("Server error", zap.Error(err))
	}

	// Shutdown modules
	log.Info("Shutting down modules...")
	if err := reg.ShutdownAll(ctx); err != nil {
		log.Error("Failed to shutdown modules gracefully", zap.Error(err))
	}

	log.Info("ModularMonolith stopped")
}

func initializeDatabases(cfg *config.Config, log *zap.Logger) error {
	// This is a placeholder for database migrations
	// In production, run migrations before starting the server
	log.Info("Database migrations should be run before starting the server")
	log.Info("Run: make migrate-up")
	return nil
}

func initializePostgreSQL(cfg *config.Config, log *zap.Logger) (*gorm.DB, error) {
	// Determine GORM log level based on environment
	logLevel := gormlogger.Silent
	if cfg.IsDevelopment() {
		logLevel = gormlogger.Info
	}

	return database.NewPostgres(database.PostgresConfig{
		URL:             cfg.Database.URL,
		MaxOpenConns:    cfg.Database.MaxOpenConns,
		MaxIdleConns:    cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
		LogLevel:        logLevel,
	})
}

func initializeTimescaleDB(cfg *config.Config, log *zap.Logger) (*gorm.DB, error) {
	// TimescaleDB uses the same configuration as PostgreSQL
	logLevel := gormlogger.Silent
	if cfg.IsDevelopment() {
		logLevel = gormlogger.Warn // Less verbose for read-only DB
	}

	return database.NewTimescaleDB(database.PostgresConfig{
		URL:             cfg.Timescale.URL,
		MaxOpenConns:    cfg.Timescale.MaxOpenConns,
		MaxIdleConns:    cfg.Timescale.MaxIdleConns,
		ConnMaxLifetime: cfg.Timescale.ConnMaxLifetime,
		LogLevel:        logLevel,
	})
}
