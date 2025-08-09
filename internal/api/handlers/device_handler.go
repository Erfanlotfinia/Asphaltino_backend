package handlers

import (
	"asphaltino_api/internal/domain/device"
	"asphaltino_api/internal/pkg/errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// DeviceHandler handles HTTP requests for devices.
type DeviceHandler struct {
	deviceService device.Service
}

// NewDeviceHandler creates a new DeviceHandler instance
func NewDeviceHandler(deviceService device.Service) *DeviceHandler {
	return &DeviceHandler{
		deviceService: deviceService,
	}
}

// GetDevices godoc
func (h *DeviceHandler) GetDevices(c *gin.Context) {
	userUUID, exists := c.Get("userUUID")
	if !exists {
		c.Error(errors.NewUnauthorizedError("user not authenticated"))
		return
	}

	devices, err := h.deviceService.GetDevices(c.Request.Context(), userUUID.(string))
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"devices": devices})
}

// CreateDevice godoc
func (h *DeviceHandler) CreateDevice(c *gin.Context) {
	userUUID, exists := c.Get("userUUID")
	if !exists {
		c.Error(errors.NewUnauthorizedError("user not authenticated"))
		return
	}

	var input device.CreateDeviceInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(errors.NewBadRequestError(err.Error()))
		return
	}

	createdDevice, err := h.deviceService.CreateDevice(c.Request.Context(), &input, userUUID.(string))
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, createdDevice)
}

// GetDevice godoc
func (h *DeviceHandler) GetDevice(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		c.Error(errors.NewBadRequestError("uuid parameter is required"))
		return
	}

	userUUID, exists := c.Get("userUUID")
	if !exists {
		c.Error(errors.NewUnauthorizedError("user not authenticated"))
		return
	}

	device, err := h.deviceService.GetDeviceByUserUUID(c.Request.Context(), uuid, userUUID.(string))
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, device)
}

// UpdateDevice godoc
func (h *DeviceHandler) UpdateDevice(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		c.Error(errors.NewBadRequestError("uuid parameter is required"))
		return
	}

	var input device.UpdateDeviceInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(errors.NewBadRequestError(err.Error()))
		return
	}

	userUUID, exists := c.Get("userUUID")
	if !exists {
		c.Error(errors.NewUnauthorizedError("user not authenticated"))
		return
	}

	// Verify device belongs to user
	_, err := h.deviceService.GetDeviceByUserUUID(c.Request.Context(), uuid, userUUID.(string))
	if err != nil {
		c.Error(err)
		return
	}

	// Update device
	updatedDevice, err := h.deviceService.UpdateDevice(c.Request.Context(), uuid, &input)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"uuid":       updatedDevice.UUID,
		"name":       updatedDevice.Name,
		"user_uuid":  updatedDevice.UserUUID,
		"created_at": updatedDevice.CreatedAt,
		"updated_at": updatedDevice.UpdatedAt,
		"location": map[string]interface{}{
			"latitude":  updatedDevice.Location.Latitude,
			"longitude": updatedDevice.Location.Longitude,
			"address":   updatedDevice.Location.Address,
		},
	})
}

// DeleteDevice godoc
func (h *DeviceHandler) DeleteDevice(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		c.Error(errors.NewBadRequestError("uuid parameter is required"))
		return
	}

	userUUID, exists := c.Get("userUUID")
	if !exists {
		c.Error(errors.NewUnauthorizedError("user not authenticated"))
		return
	}

	// Verify device belongs to user
	_, err := h.deviceService.GetDeviceByUserUUID(c.Request.Context(), uuid, userUUID.(string))
	if err != nil {
		c.Error(err)
		return
	}

	err = h.deviceService.DeleteDevice(c.Request.Context(), uuid)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Device deleted successfully"})
}

// GenerateNewAPIKey godoc
func (h *DeviceHandler) GenerateNewAPIKey(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		c.Error(errors.NewBadRequestError("uuid parameter is required"))
		return
	}

	userUUID, exists := c.Get("userUUID")
	if !exists {
		c.Error(errors.NewUnauthorizedError("user not authenticated"))
		return
	}

	// Verify device belongs to user
	_, err := h.deviceService.GetDeviceByUserUUID(c.Request.Context(), uuid, userUUID.(string))
	if err != nil {
		c.Error(err)
		return
	}

	newAPIKey, err := h.deviceService.GenerateNewAPIKey(c.Request.Context(), uuid)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"api_key": newAPIKey})
}
