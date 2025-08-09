package device

import (
	"asphaltino_api/internal/models"
	"asphaltino_api/internal/pkg/errors"
	"context"
)

// Service defines device domain operations
type Service interface {
	CreateDevice(ctx context.Context, input *CreateDeviceInput, userUUID string) (*models.Device, error)
	GetDevice(ctx context.Context, uuid string) (*models.Device, error)
	GetDeviceByUserUUID(ctx context.Context, deviceUUID, userUUID string) (*models.Device, error)
	GetDevices(ctx context.Context, userUUID string) ([]*models.Device, error)
	UpdateDevice(ctx context.Context, uuid string, input *UpdateDeviceInput) (*models.Device, error)
	DeleteDevice(ctx context.Context, uuid string) error
	GenerateNewAPIKey(ctx context.Context, uuid string) (string, error)
	GetDeviceByAPIKey(ctx context.Context, apiKey string) (*models.Device, error)
}

// Repository defines device data access operations
type Repository interface {
	Create(ctx context.Context, device *models.Device) error
	FindByUUID(ctx context.Context, uuid string) (*models.Device, error)
	FindByUUIDAndUserUUID(ctx context.Context, deviceUUID, userUUID string) (*models.Device, error)
	FindByUserUUID(ctx context.Context, userUUID string) ([]*models.Device, error)
	FindByAPIKey(ctx context.Context, apiKey string) (*models.Device, error)
	Update(ctx context.Context, device *models.Device) error
	Delete(ctx context.Context, uuid string) (int64, error)
	UpdateAPIKey(ctx context.Context, uuid string, apiKey string) (int64, error)
	CheckUserExists(ctx context.Context, uuid string) (bool, error)
}

// LocationRepository defines location data access operations
type LocationRepository interface {
	Create(ctx context.Context, location *models.Location) error
	FindByDeviceUUID(ctx context.Context, deviceUUID string) (*models.Location, error)
	Update(ctx context.Context, location *models.Location) error
	UpdatePartial(ctx context.Context, deviceUUID string, updates map[string]interface{}) error
	Delete(ctx context.Context, deviceUUID string) (int64, error)
}

// DTOs and inputs

// CreateDeviceInput for device creation
type CreateDeviceInput struct {
	Name     string         `json:"name" binding:"required"`
	Location *LocationInput `json:"location" binding:"required"`
}

// LocationInput for device location
type LocationInput struct {
	Latitude  float64 `json:"latitude" binding:"required"`
	Longitude float64 `json:"longitude" binding:"required"`
	Address   string  `json:"address"`
}

// UpdateDeviceInput for device updates
type UpdateDeviceInput struct {
	Name     *string        `json:"name,omitempty"`
	Location *LocationInput `json:"location,omitempty"`
}

// Validation methods
func (i *CreateDeviceInput) Validate() error {
	if i.Name == "" {
		return errors.NewValidationError("name", "cannot be empty")
	}
	if i.Location.Latitude == 0 && i.Location.Longitude == 0 {
		return errors.NewValidationError("location", "latitude and longitude cannot both be zero")
	}
	return nil
}
