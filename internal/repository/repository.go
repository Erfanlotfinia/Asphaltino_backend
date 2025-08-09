package repository

import (
	"asphaltino_api/internal/models"
	"context"
	"time"

	"github.com/google/uuid"
)

// UserRepository defines the interface for user data access
type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	FindByUUID(ctx context.Context, id uuid.UUID) (*models.User, error)
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, offset, limit int) ([]*models.User, error)
}

// DeviceRepository defines the interface for device data access
type DeviceRepository interface {
	Create(ctx context.Context, device *models.Device) error
	FindByUUID(ctx context.Context, id uuid.UUID) (*models.Device, error)
	FindByAPIKey(ctx context.Context, apiKey string) (*models.Device, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) ([]*models.Device, error)
	Update(ctx context.Context, device *models.Device) error
	UpdateLastSeen(ctx context.Context, id uuid.UUID, lastSeen time.Time) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// DataRepository defines the interface for sensor data access
type DataRepository interface {
	Create(ctx context.Context, data *models.Data) error
	FindByUUID(ctx context.Context, id uuid.UUID) (*models.Data, error)
	FindByDeviceUUID(ctx context.Context, deviceID uuid.UUID, startTime, endTime time.Time, limit int) ([]*models.Data, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// LocationRepository defines the interface for location data access
type LocationRepository interface {
	Create(ctx context.Context, location *models.Location) error
	FindByDeviceUUID(ctx context.Context, deviceID uuid.UUID) (*models.Location, error)
	Update(ctx context.Context, location *models.Location) error
	Delete(ctx context.Context, deviceID uuid.UUID) error
}

// TokenRepository defines the interface for token storage
type TokenRepository interface {
	StoreAccessToken(ctx context.Context, userID uuid.UUID, token string, expiry time.Duration) error
	StoreRefreshToken(ctx context.Context, userID uuid.UUID, token string, expiry time.Duration) error
	GetUserIDByAccessToken(ctx context.Context, token string) (uuid.UUID, error)
	GetUserIDByRefreshToken(ctx context.Context, token string) (uuid.UUID, error)
	RevokeTokens(ctx context.Context, userID uuid.UUID) error
}
