package middleware

import (
	"asphaltino_api/internal/domain/device"
	"asphaltino_api/internal/pkg/errors"
	"github.com/gin-gonic/gin"
)

// DeviceAuthMiddleware handles device authentication
type DeviceAuthMiddleware struct {
	deviceService device.Service
}

// NewDeviceAuthMiddleware creates a new DeviceAuthMiddleware
func NewDeviceAuthMiddleware(deviceService device.Service) *DeviceAuthMiddleware {
	return &DeviceAuthMiddleware{
		deviceService: deviceService,
	}
}

// AuthenticateDevice authenticates a device using API key
func (m *DeviceAuthMiddleware) AuthenticateDevice() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get API key from header
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			c.Error(errors.NewUnauthorizedError("missing API key"))
			c.Abort()
			return
		}

		// Verify API key
		device, err := m.deviceService.GetDeviceByAPIKey(c.Request.Context(), apiKey)
		if err != nil {
			c.Error(errors.NewUnauthorizedError("invalid API key"))
			c.Abort()
			return
		}

		// Set device in context
		c.Set("deviceUUID", device.UUID)
		c.Set("userUUID", device.UserUUID)
		c.Set("isDeviceAuthenticated", true)

		c.Next()
	}
}
