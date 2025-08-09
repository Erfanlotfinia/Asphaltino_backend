package middleware

import (
	"asphaltino_api/internal/service"
	"asphaltino_api/pkg/logger"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware handles authentication for protected routes
type AuthMiddleware struct {
	authService service.AuthService
	logger      logger.Logger
}

// NewAuthMiddleware creates a new auth middleware
func NewAuthMiddleware(authService service.AuthService) *AuthMiddleware {
	return &AuthMiddleware{
		authService: authService,
		logger:      logger.NewLogger("info"),
	}
}

// Authenticate verifies the JWT token in the Authorization header
func (m *AuthMiddleware) Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization header is required",
			})
			return
		}

		// Check Bearer prefix
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization header format must be Bearer {token}",
			})
			return
		}

		// Validate token
		token := parts[1]
		claims, err := m.authService.ValidateToken(c, token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired token",
			})
			return
		}

		// Set user in context for downstream handlers
		c.Set("user_id", claims.Subject)
		c.Set("user_uuid", claims.Subject)
		c.Set("userUUID", claims.Subject)
		c.Next()
	}
}

// APIKeyMiddleware authenticates devices using API keys
func APIKeyMiddleware(authService service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "API key is required",
			})
			return
		}

		// Validate API key and get device
		device, err := authService.ValidateAPIKey(c, apiKey)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid API key",
			})
			return
		}

		// Set device info in context
		c.Set("device_uuid", device.UUID)
		c.Set("user_uuid", device.UserUUID)
		c.Next()
	}
}
