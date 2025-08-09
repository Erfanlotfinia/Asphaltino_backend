package interfaces

import (
	"asphaltino_api/internal/domain/auth"
	"asphaltino_api/internal/domain/data"
	"asphaltino_api/internal/domain/device"
	"asphaltino_api/internal/domain/user"
	"asphaltino_api/internal/models"
	"context"
	"time"
)

// Legacy interfaces for backward compatibility
// These will be phased out in favor of domain interfaces

// ILegacyUserService defines the legacy interface for the user service.
type ILegacyUserService interface {
	GetUsers(ctx context.Context) ([]models.User, error)
	GetUser(ctx context.Context, uuid string) (*models.User, error)
	GetUserDevices(ctx context.Context, uuid string) ([]*models.Device, error)
	UpdateUser(ctx context.Context, uuid string, input models.UserUpdateInput) (*models.User, error)
	DeleteUser(ctx context.Context, uuid string) error
	ChangePassword(ctx context.Context, uuid string, oldPassword, newPassword string) error
}

// IUserService defines user service interface
type IUserService interface {
	GetUser(ctx context.Context, uuid string) (*models.User, error)
	GetUsers(ctx context.Context, filters *user.GetUsersFilter) (*user.GetUsersResponse, error)
	CreateUser(ctx context.Context, input *user.CreateUserInput) (*models.User, error)
	UpdateUser(ctx context.Context, uuid string, input *user.UpdateUserInput) (*models.User, error)
	DeleteUser(ctx context.Context, uuid string) error
	ChangePassword(ctx context.Context, uuid string, input *user.ChangePasswordInput) error
	GetUserDevices(ctx context.Context, uuid string) ([]*models.Device, error)
	FindByUsername(ctx context.Context, username string) (*models.User, error)
	GetUserDashboard(ctx context.Context, userUUID string) (*user.DashboardResponse, error)
	GetUserWithDevices(ctx context.Context, userID int) (*user.UserWithDeviceResponse, error)
}

// IDeviceService defines device service interface
type IDeviceService interface {
	CreateDevice(ctx context.Context, input *device.CreateDeviceInput, userUUID string) (*models.Device, error)
	GetDevice(ctx context.Context, uuid string) (*models.Device, error)
	GetDeviceByUserUUID(ctx context.Context, deviceUUID, userUUID string) (*models.Device, error)
	GetDevices(ctx context.Context, userUUID string) ([]*models.Device, error)
	UpdateDevice(ctx context.Context, uuid string, input *device.UpdateDeviceInput) (*models.Device, error)
	DeleteDevice(ctx context.Context, uuid string) error
	GenerateNewAPIKey(ctx context.Context, uuid string) (string, error)
	GetDeviceByAPIKey(ctx context.Context, apiKey string) (*models.Device, error)
}

// IDataService defines data service interface
type IDataService interface {
	CreateData(ctx context.Context, input *data.CreateDataInput) (*models.Data, error)
	BulkCreateData(ctx context.Context, inputs []*data.CreateDataInput) (*data.BulkCreateResponse, error)
	GetData(ctx context.Context, uuid string) (*models.Data, error)
	GetLatestData(ctx context.Context, deviceUUID string) (*models.Data, error)
	GetDataByDevice(ctx context.Context, deviceUUID string, opts *data.QueryOptions) (*data.ListResponse, error)
	GetDataStats(ctx context.Context, deviceUUID string, startTime, endTime *time.Time) (*data.StatsResponse, error)
	DeleteData(ctx context.Context, uuid string) error
	GetStats(ctx context.Context, deviceUUID string, startTime, endTime *time.Time) (*data.StatsResponse, error)
	PurgeOldData(ctx context.Context, deviceUUID string, olderThan time.Time) (int64, error)
}

// IAuthService defines the legacy interface for the authentication service.
// Deprecated: Use auth.Service instead
type IAuthService = auth.Service

// Application layer interfaces
type IOrchestrationService interface {
	CreateUserWithDevice(ctx context.Context, userInput *user.CreateUserInput, deviceInput *device.CreateDeviceInput) (*user.UserWithDeviceResponse, error)
	GetUserDashboard(ctx context.Context, userUUID string) (*user.DashboardResponse, error)
}

// Cross-cutting concern interfaces
type INotificationService interface {
	SendWelcomeEmail(ctx context.Context, userEmail, username string) error
	SendPasswordResetEmail(ctx context.Context, userEmail, resetToken string) error
	SendDeviceAlert(ctx context.Context, deviceUUID string, alertType string, message string) error
}

type ICacheService interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl int) error
	Delete(ctx context.Context, key string) error
	InvalidatePattern(ctx context.Context, pattern string) error
}

type IEventBus interface {
	Publish(ctx context.Context, event Event) error
	Subscribe(ctx context.Context, eventType string, handler EventHandler) error
}

type Event interface {
	Type() string
	Payload() interface{}
	Timestamp() int64
}

type EventHandler interface {
	Handle(ctx context.Context, event Event) error
}

// Type aliases for backward compatibility
type DataService = IDataService
type UserService = IUserService
type DeviceService = IDeviceService
type AuthService = IAuthService
