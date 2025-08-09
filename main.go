package main

import (
	"asphaltino_api/config"
	"asphaltino_api/internal/models"
	"asphaltino_api/pkg/logger"
	"asphaltino_api/server"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

// @title           Asphalt API
// @version         1.0
// @description     Weather and road condition monitoring API.
// @termsOfService  http://swagger.io/terms/
// @contact.name    API Support
// @contact.email   support@example.com
// @license.name    Apache 2.0
// @license.url     http://www.apache.org/licenses/LICENSE-2.0.html
// @host            0.0.0.0:8080
// @BasePath        /api/v1
// @schemes         http https
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name X-API-Key
// @description Device API key for IoT device authentication


func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Set Gin mode based on environment
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize logger
	appLogger := logger.NewLogger(cfg.Logger.Level)

	// Connect to database
	db, err := config.ConnectDatabase(cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
		return
	}

	// Auto migrate models
	if err := runMigrations(db); err != nil {
		log.Fatal().Err(err).Msg("Database migration failed")
		return
	}

	// Connect to Redis
	redisClient, err := config.ConnectRedis(cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to Redis")
		return
	}

	// Create server
	srv, err := server.New(&server.ServerConfig{
		Config: cfg,
		DB:     db,
		Redis:  redisClient,
		Logger: appLogger,
	})
	if err != nil {
		appLogger.Fatal("Failed to create server", logger.Error(err))
		return
	}

	// Create a channel to listen for errors coming from the server
	serverErrors := make(chan error, 1)

	// Start server in a separate goroutine
	go func() {
		appLogger.Info("Starting server on port " + cfg.Server.Port)
		serverErrors <- srv.ListenAndServe()
	}()

	// Create a channel to listen for interrupt signals
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Block until we receive a signal or an error from the server
	select {
	case err := <-serverErrors:
		if err != nil {
			appLogger.Fatal("Server error", logger.Error(err))
		}
	case <-shutdown:
		appLogger.Info("Shutdown signal received")

		// Perform graceful shutdown
		if err := srv.Shutdown(); err != nil {
			appLogger.Error("Server shutdown error", logger.Error(err))
			os.Exit(1)
		}

		appLogger.Info("Server shutdown complete")
	}
}

// runMigrations runs database migrations
func runMigrations(db *gorm.DB) error {
	models := []interface{}{
		&models.User{},
		&models.Device{},
		&models.Data{},
		&models.Location{},
	}

	if err := db.AutoMigrate(models...); err != nil {
		return err
	}

	log.Info().Msg(fmt.Sprintf("🔄 Database schema migration completed (%d tables)", len(models)))
	return nil
}
