package container

import (
	"asphaltino_api/config"
	"asphaltino_api/internal/health"
	"asphaltino_api/internal/interfaces"
	"asphaltino_api/internal/repository"
	"asphaltino_api/internal/repository/postgres"
	"asphaltino_api/internal/repository/redis"
	"asphaltino_api/internal/service"
	"asphaltino_api/pkg/logger"

	StdRedis "github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

// DomainServices holds domain-specific services
type DomainServices struct {
	Auth   service.AuthService
	User   interfaces.IUserService
	Device interfaces.IDeviceService
	Data   interfaces.IDataService
}

// Services holds all application services
type Services struct {
	Auth   service.AuthService
	User   interfaces.IUserService
	Device interfaces.IDeviceService
	Data   interfaces.IDataService
}

// Repositories holds all repositories
type Repositories struct {
	UserRepository     repository.UserRepository
	DeviceRepository   repository.DeviceRepository
	DataRepository     repository.DataRepository
	LocationRepository repository.LocationRepository
	TokenRepository    repository.TokenRepository
}

// Container holds all application dependencies
type Container struct {
	Config        *config.Config
	Logger        logger.Logger
	DB            *gorm.DB
	Redis         *StdRedis.Client
	Repositories  Repositories
	Services      Services
	HealthService *health.HealthService
}

// NewContainer creates a new dependency container
func NewContainer(cfg *config.Config, db *gorm.DB, redisClient *StdRedis.Client) (*Container, error) {
	// Create a default logger if none is provided
	appLogger := logger.NewLogger(cfg.Logger.Level)

	// Initialize repositories
	userRepo := postgres.NewUserRepository(db)
	deviceRepo := postgres.NewDeviceRepository(db)
	dataRepo := postgres.NewDataRepository(db)
	locationRepo := postgres.NewLocationRepository(db)
	tokenRepo := redis.NewTokenRepository(redisClient)

	// Initialize services
	authService := service.NewAuthService(userRepo, tokenRepo, deviceRepo, cfg)
	userService := service.NewUserService(userRepo)
	deviceService := service.NewDeviceService(deviceRepo, locationRepo, authService)
	dataService := service.NewDataService(dataRepo, deviceRepo, locationRepo)

	// Initialize health service
	healthService := health.NewHealthService(db, redisClient)

	return &Container{
		Config: cfg,
		Logger: appLogger,
		DB:     db,
		Redis:  redisClient,
		Repositories: Repositories{
			UserRepository:     userRepo,
			DeviceRepository:   deviceRepo,
			DataRepository:     dataRepo,
			LocationRepository: locationRepo,
			TokenRepository:    tokenRepo,
		},
		Services: Services{
			Auth:   authService,
			User:   userService,
			Device: deviceService,
			Data:   dataService,
		},
		HealthService: healthService,
	}, nil
}

// GetLogger returns the application logger
func (c *Container) GetLogger() logger.Logger {
	return c.Logger
}

// GetHealthService returns the health service
func (c *Container) GetHealthService() *health.HealthService {
	return c.HealthService
}

// GetDomainServices returns domain-oriented services that implement the interfaces
func (c *Container) GetDomainServices() DomainServices {
	return DomainServices{
		Auth:   c.Services.Auth,
		User:   c.Services.User,
		Device: c.Services.Device,
		Data:   c.Services.Data,
	}
}

// GetServices returns all services
func (c *Container) GetServices() Services {
	return c.Services
}

// CloseConnections closes all database connections
func (c *Container) CloseConnections() error {
	if c.Redis != nil {
		if err := c.Redis.Close(); err != nil {
			return err
		}
	}

	// Return nil since GORM doesn't expose a direct close method for DB
	return nil
}

// Cleanup is an alias for CloseConnections for backward compatibility
func (c *Container) Cleanup() error {
	return c.CloseConnections()
}
