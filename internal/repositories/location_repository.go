package repositories

import (
	"asphaltino_api/internal/interfaces"
	"asphaltino_api/internal/models"
	"context"
	"errors"

	"gorm.io/gorm"
)

// LocationRepository implements database operations for locations
type LocationRepository struct {
	db *gorm.DB
}

// NewLocationRepository creates a new LocationRepository
func NewLocationRepository(db *gorm.DB) interfaces.ILocationRepository {
	return &LocationRepository{db: db}
}

// Create creates a new location
func (r *LocationRepository) Create(ctx context.Context, location *models.Location) error {
	return r.db.WithContext(ctx).Create(location).Error
}

// FindByDeviceUUID retrieves a location by device UUID
func (r *LocationRepository) FindByDeviceUUID(ctx context.Context, deviceUUID string) (*models.Location, error) {
	var location models.Location
	if err := r.db.WithContext(ctx).Where("device_uuid = ?", deviceUUID).First(&location).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // No error, just no location found
		}
		return nil, err
	}
	return &location, nil
}

// Update updates an existing location
func (r *LocationRepository) Update(ctx context.Context, location *models.Location) error {
	return r.db.WithContext(ctx).Save(location).Error
}

// UpdatePartial updates specific fields of a location
func (r *LocationRepository) UpdatePartial(ctx context.Context, deviceUUID string, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&models.Location{}).
		Where("device_uuid = ?", deviceUUID).
		Updates(updates).Error
}

// Delete deletes a location by device UUID
func (r *LocationRepository) Delete(ctx context.Context, deviceUUID string) (int64, error) {
	result := r.db.WithContext(ctx).Where("device_uuid = ?", deviceUUID).Delete(&models.Location{})
	return result.RowsAffected, result.Error
}
