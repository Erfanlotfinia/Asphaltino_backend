package server

import (
	"asphaltino_api/config"
	"asphaltino_api/internal/api/routes"
	"asphaltino_api/internal/container"
	"asphaltino_api/pkg/logger"
	"asphaltino_api/pkg/middleware"
	"context"
	"fmt"
	"net/http"
	"time"

	_ "asphaltino_api/docs"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/rs/zerolog/log"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

// Server represents the HTTP server
type Server struct {
	config     *config.Config
	router     *gin.Engine
	httpServer *http.Server
	container  *container.Container
	logger     logger.Logger
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Config *config.Config
	DB     *gorm.DB
	Redis  *redis.Client
	Logger logger.Logger
}

// New creates and configures a new server instance
func New(cfg *ServerConfig) (*Server, error) {
	container, err := container.NewContainer(cfg.Config, cfg.DB, cfg.Redis)
	if err != nil {
		return nil, fmt.Errorf("failed to create container: %w", err)
	}

	server := &Server{
		config:    cfg.Config,
		container: container,
		logger:    cfg.Logger,
	}

	if err := server.initialize(); err != nil {
		return nil, fmt.Errorf("failed to initialize server: %w", err)
	}

	return server, nil
}

// initialize sets up all server components
func (s *Server) initialize() error {
	s.createRouter()
	s.setupMiddleware()
	s.setupRoutes()
	s.setupDocumentationRoutes()

	s.httpServer = &http.Server{
		Addr:    ":" + s.config.Server.Port,
		Handler: s.router,
	}

	s.logger.Info("🌐 Server components initialized",
		logger.String("🔌 port", s.config.Server.Port),
		logger.String("🎯 mode", gin.Mode()),
		logger.String("🛡️ cors", "enabled"),
		logger.String("📚 docs", "/swagger/"),
		logger.String("🔍 health", "/api/v1/health"))

	return nil
}

// createRouter creates the Gin router
func (s *Server) createRouter() {
	s.router = gin.New()
}

// setupMiddleware configures global middleware
func (s *Server) setupMiddleware() {
	// Add request ID middleware
	s.router.Use(middleware.RequestID())

	// Add logger middleware
	s.router.Use(middleware.ColoredGinLogger(s.logger))

	// Add error handler middleware
	s.router.Use(middleware.ErrorHandler(s.logger))

	// Add CORS middleware
	s.router.Use(s.corsMiddleware())
}

// corsMiddleware returns configured CORS middleware
func (s *Server) corsMiddleware() gin.HandlerFunc {
	return cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"*"},
		ExposeHeaders:    []string{"Content-Length", "X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	})
}

// setupRoutes configures all server routes using the routes package
func (s *Server) setupRoutes() {
	// Register health check endpoint
	s.router.GET("/health", s.container.GetHealthService().HealthHandler())

	// Register API routes
	routes.RegisterRoutes(s.router, s.container)
}

// setupDocumentationRoutes configures Swagger documentation endpoints
func (s *Server) setupDocumentationRoutes() {
	s.router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}

// ListenAndServe starts the HTTP server
func (s *Server) ListenAndServe() error {
	return s.httpServer.ListenAndServe()
}

// Shutdown initiates server shutdown
func (s *Server) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	log.Info().Msg("Closing database connections...")
	if err := s.container.CloseConnections(); err != nil {
		log.Error().Err(err).Msg("Error closing connections")
	}

	log.Info().Msg("Shutting down HTTP server...")
	if err := s.httpServer.Shutdown(ctx); err != nil {
		return err
	}

	return nil
}
