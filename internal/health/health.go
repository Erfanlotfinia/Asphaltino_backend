package health

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

// HealthService provides health checking functionality
type HealthService struct {
	db  *gorm.DB
	rdb *redis.Client
}

// HealthStatus represents the status of the service
type HealthStatus struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version"`
	Details   struct {
		Database struct {
			Status  string `json:"status"`
			Message string `json:"message,omitempty"`
		} `json:"database"`
		Redis struct {
			Status  string `json:"status"`
			Message string `json:"message,omitempty"`
		} `json:"redis"`
	} `json:"details"`
}

// NewHealthService creates a new health service
func NewHealthService(db *gorm.DB, rdb *redis.Client) *HealthService {
	return &HealthService{
		db:  db,
		rdb: rdb,
	}
}

// Check performs a health check
func (h *HealthService) Check(ctx context.Context) (HealthStatus, error) {
	status := HealthStatus{
		Timestamp: time.Now(),
		Version:   "1.0.0", // This should be retrieved from a version package
	}

	// Check database connection
	sqlDB, err := h.db.DB()
	if err != nil {
		status.Details.Database.Status = "down"
		status.Details.Database.Message = err.Error()
	} else if err := sqlDB.Ping(); err != nil {
		status.Details.Database.Status = "down"
		status.Details.Database.Message = err.Error()
	} else {
		status.Details.Database.Status = "up"
	}

	// Check Redis connection
	if err := h.rdb.Ping(ctx).Err(); err != nil {
		status.Details.Redis.Status = "down"
		status.Details.Redis.Message = err.Error()
	} else {
		status.Details.Redis.Status = "up"
	}

	// Overall status is "up" only if all components are up
	if status.Details.Database.Status == "up" && status.Details.Redis.Status == "up" {
		status.Status = "healthy"
	} else {
		status.Status = "unhealthy"
	}

	return status, nil
}

// HealthHandler returns a Gin handler function for health checks
func (h *HealthService) HealthHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		status, err := h.Check(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":    "error",
				"timestamp": time.Now(),
				"message":   err.Error(),
			})
			return
		}

		httpStatus := http.StatusOK
		if status.Status != "healthy" {
			httpStatus = http.StatusServiceUnavailable
		}

		c.JSON(httpStatus, status)
	}
}
