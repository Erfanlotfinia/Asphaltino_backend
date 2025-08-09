package interfaces

import (
	"asphaltino_api/internal/models"
	"context"
)

// IUserRepository defines data access methods for users
type IUserRepository interface {
	FindAll(ctx context.Context) ([]models.User, error)
	FindByUUID(ctx context.Context, uuid string) (*models.User, error)
	FindByUsername(ctx context.Context, username string) (*models.User, error)
	FindByUsernameOrEmail(ctx context.Context, username, email string) (*models.User, error)
	Create(ctx context.Context, user *models.User) error
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, uuid string) (int64, error)
	UpdatePassword(ctx context.Context, uuid string, hashedPassword string) error
	GetUserDevices(ctx context.Context, uuid string) ([]*models.Device, error)
}

// IDeviceRepository defines data access methods for devices
type IDeviceRepository interface {
	Create(ctx context.Context, device *models.Device) error
	FindByUUID(ctx context.Context, uuid string) (*models.Device, error)
	FindByUUIDAndUserUUID(ctx context.Context, deviceUUID, userUUID string) (*models.Device, error)
	FindByUserUUID(ctx context.Context, userUUID string) ([]*models.Device, error)
	Update(ctx context.Context, device *models.Device) error
	UpdatePartial(ctx context.Context, uuid string, updates map[string]interface{}) error
	Delete(ctx context.Context, uuid string) (int64, error)
	UpdateAPIKey(ctx context.Context, uuid string, apiKey string) (int64, error)
	CheckUserExists(ctx context.Context, uuid string) (bool, error)
}

// ILocationRepository defines data access methods for locations
type ILocationRepository interface {
	Create(ctx context.Context, location *models.Location) error
	FindByDeviceUUID(ctx context.Context, deviceUUID string) (*models.Location, error)
	Update(ctx context.Context, location *models.Location) error
	UpdatePartial(ctx context.Context, deviceUUID string, updates map[string]interface{}) error
	Delete(ctx context.Context, deviceUUID string) (int64, error)
}
