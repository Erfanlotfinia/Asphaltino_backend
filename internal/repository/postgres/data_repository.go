package postgres

import (
	"asphaltino_api/internal/models"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DataRepository struct {
	db *gorm.DB
}

// NewDataRepository creates a new data repository
func NewDataRepository(db *gorm.DB) *DataRepository {
	return &DataRepository{db: db}
}

// Create creates a new data record
func (r *DataRepository) Create(ctx context.Context, data *models.Data) error {
	return r.db.WithContext(ctx).Create(data).Error
}

// FindByUUID finds a data record by UUID
func (r *DataRepository) FindByUUID(ctx context.Context, id uuid.UUID) (*models.Data, error) {
	var data models.Data
	if err := r.db.WithContext(ctx).First(&data, "uuid = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("data not found")
		}
		return nil, err
	}
	return &data, nil
}

// FindByDeviceUUID finds data records by device UUID with time range and limit
func (r *DataRepository) FindByDeviceUUID(ctx context.Context, deviceID uuid.UUID, startTime, endTime time.Time, limit int) ([]*models.Data, error) {
	var data []*models.Data
	query := r.db.WithContext(ctx).Where("device_id = ?", deviceID)

	if !startTime.IsZero() {
		query = query.Where("created_at >= ?", startTime)
	}
	if !endTime.IsZero() {
		query = query.Where("created_at <= ?", endTime)
	}

	if limit > 0 {
		query = query.Limit(limit)
	}

	if err := query.Order("created_at DESC").Find(&data).Error; err != nil {
		return nil, err
	}
	return data, nil
}

// Update updates a data record
func (r *DataRepository) Update(ctx context.Context, data *models.Data) error {
	return r.db.WithContext(ctx).Save(data).Error
}

// Delete deletes a data record
func (r *DataRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Data{}, "uuid = ?", id).Error
}
