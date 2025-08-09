package routes

import (
	"asphaltino_api/internal/api/handlers"
	"asphaltino_api/internal/api/middleware"
	"asphaltino_api/internal/container"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes sets up all API routes with their handlers
func RegisterRoutes(router *gin.Engine, container *container.Container) {
	// Get domain services from the container
	domainServices := container.GetDomainServices()
	allServices := container.GetServices()

	// Create handlers using domain services
	userHandler := handlers.NewUserHandler(domainServices.User)
	deviceHandler := handlers.NewDeviceHandler(domainServices.Device)
	dataHandler := handlers.NewDataHandler(domainServices.Data)

	// Auth service - use the service directly since it implements the interface
	authService := allServices.Auth
	authHandler := handlers.NewAuthHandler(authService)

	// Create middleware
	authMiddleware := middleware.NewAuthMiddleware(authService)
	errorMiddleware := middleware.NewErrorMiddleware(container.GetLogger())

	// Apply global middleware
	router.Use(errorMiddleware.HandleErrors())

	// API v1 routes
	v1 := router.Group("/api/v1")

	// Health check endpoint - no auth required
	v1.GET("/health", container.GetHealthService().HealthHandler())

	// Auth routes - no authentication required
	authRoutes := v1.Group("/auth")
	{
		authRoutes.POST("/login", authHandler.Login)
		authRoutes.POST("/refresh", authHandler.RefreshToken)
		authRoutes.POST("/register", authHandler.Register)
	}

	// Authenticated routes
	api := v1.Group("")
	api.Use(authMiddleware.Authenticate())

	// Auth routes that require authentication
	api.POST("/auth/logout", authHandler.Logout)

	// User routes
	users := api.Group("/users")
	{
		users.GET("", userHandler.GetUsers)
		users.POST("", userHandler.CreateUser)
		users.GET("/:uuid", userHandler.GetUser)
		users.PUT("/:uuid", userHandler.UpdateUser)
		users.DELETE("/:uuid", userHandler.DeleteUser)
		users.POST("/:uuid/change-password", userHandler.ChangePassword)
		users.GET("/:uuid/devices", userHandler.GetUserDevices)
	}

	// Device routes
	devices := api.Group("/devices")
	{
		devices.GET("", deviceHandler.GetDevices)
		devices.POST("", deviceHandler.CreateDevice)
		devices.GET("/:uuid", deviceHandler.GetDevice)
		devices.PUT("/:uuid", deviceHandler.UpdateDevice)
		devices.DELETE("/:uuid", deviceHandler.DeleteDevice)
		devices.POST("/:uuid/regenerate-api-key", deviceHandler.GenerateNewAPIKey)
	}

	// Data routes
	dataRoutes := api.Group("/data")
	{
		dataRoutes.POST("", dataHandler.CreateData)
		dataRoutes.POST("/bulk", dataHandler.BulkCreateData)
		dataRoutes.GET("/device/:device_uuid", dataHandler.GetDataByDevice)
		dataRoutes.GET("/device/:device_uuid/latest", dataHandler.GetLatestData)
		dataRoutes.GET("/device/:device_uuid/stats", dataHandler.GetDataStats)
	}

	// Device data submission endpoint - uses API key authentication
	deviceDataRoutes := v1.Group("/data/submit")
	deviceDataRoutes.Use(middleware.APIKeyMiddleware(authService))
	{
		deviceDataRoutes.POST("", dataHandler.SubmitData)
	}
}
