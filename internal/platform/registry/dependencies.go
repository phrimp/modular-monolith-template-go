package registry

import (
	"modular-monolith-template/internal/shared/cache"
	"modular-monolith-template/internal/shared/config"
	"modular-monolith-template/internal/shared/crypto"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Dependencies contains shared resources for all modules
// This acts as a dependency injection container
type Dependencies struct {
	// Configuration
	Config *config.Config

	// Databases
	DB          *gorm.DB      // ops_db (PostgreSQL) - read/write
	RedisClient *redis.Client // Redis client

	// Cache
	Cache *cache.Cache

	// Logger
	Logger *zap.Logger

	// Token Manager (JWT)
	TokenManager *crypto.TokenManager

	// Additional services can be added here
	// EventBus     *events.Bus
	// StorageClient *storage.Client
}

// NewDependencies creates a new dependencies container
func NewDependencies(
	cfg *config.Config,
	db *gorm.DB,
	timescaleDB *gorm.DB,
	redisClient *redis.Client,
	logger *zap.Logger,
) *Dependencies {
	// Create cache wrapper
	cacheWrapper := cache.NewCache(redisClient)

	// Create token manager
	tokenManager := crypto.NewTokenManager(
		cfg.JWT.Secret,
		cfg.JWT.AccessTokenExpiry,
		cfg.JWT.RefreshTokenExpiry,
	)

	return &Dependencies{
		Config:       cfg,
		DB:           db,
		RedisClient:  redisClient,
		Cache:        cacheWrapper,
		Logger:       logger,
		TokenManager: tokenManager,
	}
}
