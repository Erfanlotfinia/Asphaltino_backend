package repositories

import (
	"asphaltino_api/internal/interfaces"
	"asphaltino_api/internal/models"
	pkgErrors "asphaltino_api/internal/pkg/errors"
	"context"
	"errors"

	"gorm.io/gorm"
)

// DeviceRepository implements database operations for devices
type DeviceRepository struct {
	db *gorm.DB
}

// NewDeviceRepository creates a new DeviceRepository
func NewDeviceRepository(db *gorm.DB) interfaces.IDeviceRepository {
	return &DeviceRepository{db: db}
}

// Create creates a new device
func (r *DeviceRepository) Create(ctx context.Context, device *models.Device) error {
	return r.db.WithContext(ctx).Create(device).Error
}

// FindByUUID retrieves a device by UUID
func (r *DeviceRepository) FindByUUID(ctx context.Context, uuid string) (*models.Device, error) {
	var device models.Device
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("Location").
		Where("uuid = ?", uuid).
		First(&device).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, pkgErrors.NewNotFoundError("device not found")
		}
		return nil, err
	}

	return &device, nil
}

// FindByUUIDAndUserUUID retrieves a device by its UUID and user UUID
func (r *DeviceRepository) FindByUUIDAndUserUUID(ctx context.Context, deviceUUID, userUUID string) (*models.Device, error) {
	var device models.Device
	err := r.db.WithContext(ctx).
		Preload("Location").
		Where("uuid = ? AND user_uuid = ?", deviceUUID, userUUID).
		First(&device).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, pkgErrors.NewNotFoundError("device not found")
		}
		return nil, err
	}

	return &device, nil
}

// FindByUserUUID retrieves devices by user UUID
func (r *DeviceRepository) FindByUserUUID(ctx context.Context, userUUID string) ([]*models.Device, error) {
	var devices []*models.Device
	query := r.db.WithContext(ctx).Preload("Location")

	if userUUID != "" {
		query = query.Where("user_uuid = ?", userUUID)
	}

	if err := query.Find(&devices).Error; err != nil {
		return nil, err
	}

	return devices, nil
}

// Update updates an existing device
func (r *DeviceRepository) Update(ctx context.Context, device *models.Device) error {
	return r.db.WithContext(ctx).Save(device).Error
}

// UpdatePartial updates specific fields of a device
func (r *DeviceRepository) UpdatePartial(ctx context.Context, uuid string, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&models.Device{}).Where("uuid = ?", uuid).Updates(updates).Error
}

// Delete deletes a device by UUID
func (r *DeviceRepository) Delete(ctx context.Context, uuid string) (int64, error) {
	result := r.db.WithContext(ctx).Where("uuid = ?", uuid).Delete(&models.Device{})
	return result.RowsAffected, result.Error
}

// UpdateAPIKey updates a device's API key
func (r *DeviceRepository) UpdateAPIKey(ctx context.Context, uuid string, apiKey string) (int64, error) {
	result := r.db.WithContext(ctx).
		Model(&models.Device{}).
		Where("uuid = ?", uuid).
		Update("api_key", apiKey)

	return result.RowsAffected, result.Error
}

// CheckUserExists checks if a user exists
func (r *DeviceRepository) CheckUserExists(ctx context.Context, uuid string) (bool, error) {
	var exists bool
	err := r.db.WithContext(ctx).
		Model(&models.User{}).
		Select("1").
		Where("uuid = ?", uuid).
		Find(&exists).Error

	return exists, err
}
