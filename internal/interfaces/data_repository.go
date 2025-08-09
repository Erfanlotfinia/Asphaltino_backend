package interfaces

import (
	"asphaltino_api/internal/models"
	"context"
	"time"

	"gorm.io/gorm"
)

// IDataRepository defines the interface for data repository operations
type IDataRepository interface {
	Create(ctx context.Context, data *models.Data) error
	FindByUUID(ctx context.Context, uuid string) (*models.Data, error)
	FindByDeviceUUID(ctx context.Context, deviceUUID string, opts *models.DataQueryOptions) ([]*models.Data, int64, error)
	GetLatestByDeviceUUID(ctx context.Context, deviceUUID string) (*models.Data, error)
	GetStats(ctx context.Context, deviceUUID string, startTime, endTime *time.Time) (*models.DataStatsResponse, error)
	Delete(ctx context.Context, uuid string) (int64, error)
	BulkCreate(ctx context.Context, dataPoints []*models.Data) (int, []error)
	FindByMultipleDeviceUUIDs(ctx context.Context, deviceUUIDs []string, opts *models.DataQueryOptions) ([]*models.Data, int64, error)
	GetMultipleLatestByDeviceUUIDs(ctx context.Context, deviceUUIDs []string) (map[string]*models.Data, error)
	BulkDelete(ctx context.Context, uuids []string) (int64, error)
	DeleteByDeviceUUID(ctx context.Context, deviceUUID string) (int64, error)
	DeleteDataOlderThan(ctx context.Context, deviceUUID string, olderThan time.Time) (int64, error)
	GetAggregatedDataByTimeWindow(ctx context.Context, deviceUUID string, timeWindow string, startTime, endTime *time.Time) ([]models.DataAggregate, error)
	GetDataCountByTimeRange(ctx context.Context, deviceUUID string) (*models.DataCountResponse, error)
	CreateWithTransaction(tx *gorm.DB, data *models.Data) error
	ExecuteInTransaction(ctx context.Context, fn func(tx *gorm.DB) error) error
}
