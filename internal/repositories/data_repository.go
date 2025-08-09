package repositories

import (
	"asphaltino_api/internal/interfaces"
	"asphaltino_api/internal/models"
	pkgErrors "asphaltino_api/internal/pkg/errors"
	"context"
	stdErrors "errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// DataRepository implements database operations for data points
type DataRepository struct {
	db *gorm.DB
}

// NewDataRepository creates a new DataRepository
func NewDataRepository(db *gorm.DB) interfaces.IDataRepository {
	return &DataRepository{db: db}
}

// Create creates a new data record
func (r *DataRepository) Create(ctx context.Context, data *models.Data) error {
	return r.db.WithContext(ctx).Create(data).Error
}

// FindByUUID retrieves a data record by UUID
func (r *DataRepository) FindByUUID(ctx context.Context, uuid string) (*models.Data, error) {
	var data models.Data
	if err := r.db.WithContext(ctx).
		Preload("Device").
		Where("uuid = ?", uuid).
		First(&data).Error; err != nil {
		if stdErrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, pkgErrors.NewNotFoundError("data not found")
		}
		return nil, fmt.Errorf("failed to fetch data: %w", err)
	}
	return &data, nil
}

// FindByDeviceUUID retrieves data points for a device with pagination and filtering
func (r *DataRepository) FindByDeviceUUID(ctx context.Context, deviceUUID string, opts *models.DataQueryOptions) ([]*models.Data, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.Data{}).Where("device_uuid = ?", deviceUUID)

	// Apply time range filter if provided
	if opts.StartTime != nil && opts.EndTime != nil {
		query = query.Where("timestamp BETWEEN ? AND ?", opts.StartTime, opts.EndTime)
	} else if opts.StartTime != nil {
		query = query.Where("timestamp >= ?", opts.StartTime)
	} else if opts.EndTime != nil {
		query = query.Where("timestamp <= ?", opts.EndTime)
	}

	// Get total count
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count data records: %w", err)
	}

	// Apply ordering and pagination
	orderDir := "ASC"
	if opts.OrderDesc {
		orderDir = "DESC"
	}
	query = query.Order(fmt.Sprintf("%s %s", opts.OrderBy, orderDir)).
		Offset(opts.Offset).
		Limit(opts.Limit + 1)

	// Fetch data
	var data []*models.Data
	if err := query.Find(&data).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to fetch data records: %w", err)
	}

	return data, total, nil
}

// GetLatestByDeviceUUID retrieves the most recent data point for a device
func (r *DataRepository) GetLatestByDeviceUUID(ctx context.Context, deviceUUID string) (*models.Data, error) {
	var data models.Data
	if err := r.db.WithContext(ctx).
		Where("device_uuid = ?", deviceUUID).
		Order("timestamp DESC").
		First(&data).Error; err != nil {
		if stdErrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, pkgErrors.NewNotFoundError("no data found for device")
		}
		return nil, fmt.Errorf("failed to fetch latest data: %w", err)
	}
	return &data, nil
}

// GetStats retrieves statistical information for a device within a time range
func (r *DataRepository) GetStats(ctx context.Context, deviceUUID string, startTime, endTime *time.Time) (*models.DataStatsResponse, error) {
	query := r.db.WithContext(ctx).Model(&models.Data{}).Where("device_uuid = ?", deviceUUID)

	// Apply time range if provided
	if startTime != nil && endTime != nil {
		query = query.Where("timestamp BETWEEN ? AND ?", startTime, endTime)
	} else if startTime != nil {
		query = query.Where("timestamp >= ?", startTime)
	} else if endTime != nil {
		query = query.Where("timestamp <= ?", endTime)
	}

	var stats struct {
		Count             int64      `gorm:"column:count"`
		AvgWindSpeed      float64    `gorm:"column:avg_wind_speed"`
		MaxWindSpeed      float64    `gorm:"column:max_wind_speed"`
		MinWindSpeed      float64    `gorm:"column:min_wind_speed"`
		AvgHumidity       float64    `gorm:"column:avg_humidity"`
		AvgAirTemperature float64    `gorm:"column:avg_air_temperature"`
		AvgAsphaltTemp    float64    `gorm:"column:avg_asphalt_temp"`
		AvgBatteryLevel   float64    `gorm:"column:avg_battery_level"`
		IcingOccurrences  int64      `gorm:"column:icing_occurrences"`
		MaintenanceNeeded int64      `gorm:"column:maintenance_needed"`
		FirstTimestamp    *time.Time `gorm:"column:first_timestamp"`
		LastTimestamp     *time.Time `gorm:"column:last_timestamp"`
	}

	// Get statistics
	if err := query.Select(`
		COUNT(*) as count,
		COALESCE(AVG(wind_speed), 0) as avg_wind_speed,
		COALESCE(MAX(wind_speed), 0) as max_wind_speed,
		COALESCE(MIN(wind_speed), 0) as min_wind_speed,
		COALESCE(AVG(air_humidity), 0) as avg_humidity,
		COALESCE(AVG(air_temperature), 0) as avg_air_temperature,
		COALESCE(AVG(asphalt_temperature), 0) as avg_asphalt_temp,
		COALESCE(AVG(battery_level), 0) as avg_battery_level,
		COALESCE(SUM(CASE WHEN icing = true THEN 1 ELSE 0 END), 0) as icing_occurrences,
		COALESCE(SUM(CASE WHEN maintenance_needed = true THEN 1 ELSE 0 END), 0) as maintenance_needed,
		MIN(timestamp) as first_timestamp,
		MAX(timestamp) as last_timestamp
	`).Scan(&stats).Error; err != nil {
		return nil, fmt.Errorf("failed to calculate statistics: %w", err)
	}

	return &models.DataStatsResponse{
		Count:              stats.Count,
		AvgWindSpeed:       stats.AvgWindSpeed,
		MaxWindSpeed:       stats.MaxWindSpeed,
		MinWindSpeed:       stats.MinWindSpeed,
		AvgHumidity:        stats.AvgHumidity,
		AvgAirTemperature:  stats.AvgAirTemperature,
		AvgAsphaltTemp:     stats.AvgAsphaltTemp,
		AvgBatteryLevel:    stats.AvgBatteryLevel,
		IcingOccurrences:   stats.IcingOccurrences,
		MaintenanceNeeded:  stats.MaintenanceNeeded,
		FirstDataTimestamp: stats.FirstTimestamp,
		LastDataTimestamp:  stats.LastTimestamp,
	}, nil
}

// Delete deletes a data record by UUID
func (r *DataRepository) Delete(ctx context.Context, uuid string) (int64, error) {
	result := r.db.WithContext(ctx).Where("uuid = ?", uuid).Delete(&models.Data{})
	return result.RowsAffected, result.Error
}

// BulkCreate creates multiple data records in a single transaction
func (r *DataRepository) BulkCreate(ctx context.Context, dataPoints []*models.Data) (int, []error) {
	var errors []error
	var successCount int

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, data := range dataPoints {
			if err := tx.Create(data).Error; err != nil {
				errors = append(errors, err)
				continue
			}
			successCount++
		}
		return nil
	})

	if err != nil {
		errors = append(errors, err)
	}

	return successCount, errors
}

// FindByMultipleDeviceUUIDs retrieves data points for multiple devices with pagination and filtering
func (r *DataRepository) FindByMultipleDeviceUUIDs(ctx context.Context, deviceUUIDs []string, opts *models.DataQueryOptions) ([]*models.Data, int64, error) {
	if len(deviceUUIDs) == 0 {
		return []*models.Data{}, 0, nil
	}

	query := r.db.WithContext(ctx).Model(&models.Data{}).Where("device_uuid IN ?", deviceUUIDs)

	// Apply time range filter if provided
	if opts.StartTime != nil && opts.EndTime != nil {
		query = query.Where("timestamp BETWEEN ? AND ?", opts.StartTime, opts.EndTime)
	} else if opts.StartTime != nil {
		query = query.Where("timestamp >= ?", opts.StartTime)
	} else if opts.EndTime != nil {
		query = query.Where("timestamp <= ?", opts.EndTime)
	}

	// Get total count
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count data records: %w", err)
	}

	// Apply ordering and pagination
	orderDir := "ASC"
	if opts.OrderDesc {
		orderDir = "DESC"
	}
	query = query.Order(fmt.Sprintf("%s %s", opts.OrderBy, orderDir)).
		Offset(opts.Offset).
		Limit(opts.Limit + 1)

	// Fetch data
	var data []*models.Data
	if err := query.Find(&data).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to fetch data records: %w", err)
	}

	return data, total, nil
}

// GetMultipleLatestByDeviceUUIDs retrieves the most recent data point for multiple devices
func (r *DataRepository) GetMultipleLatestByDeviceUUIDs(ctx context.Context, deviceUUIDs []string) (map[string]*models.Data, error) {
	if len(deviceUUIDs) == 0 {
		return map[string]*models.Data{}, nil
	}

	// This query gets the latest data for each device using a subquery
	// It's more efficient than multiple database calls
	subQuery := r.db.WithContext(ctx).
		Model(&models.Data{}).
		Select("MAX(id) as id").
		Where("device_uuid IN ?", deviceUUIDs).
		Group("device_uuid")

	var latestData []*models.Data
	if err := r.db.WithContext(ctx).
		Table("(?) as latest", subQuery).
		Joins("JOIN data ON data.id = latest.id").
		Find(&latestData).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch latest data points: %w", err)
	}

	// Convert to map for easy lookup
	result := make(map[string]*models.Data, len(latestData))
	for _, data := range latestData {
		result[data.DeviceUUID] = data
	}

	return result, nil
}

// BulkDelete deletes multiple data records by UUIDs
func (r *DataRepository) BulkDelete(ctx context.Context, uuids []string) (int64, error) {
	if len(uuids) == 0 {
		return 0, nil
	}

	result := r.db.WithContext(ctx).Where("uuid IN ?", uuids).Delete(&models.Data{})
	return result.RowsAffected, result.Error
}

// DeleteByDeviceUUID deletes all data records for a specific device
func (r *DataRepository) DeleteByDeviceUUID(ctx context.Context, deviceUUID string) (int64, error) {
	result := r.db.WithContext(ctx).Where("device_uuid = ?", deviceUUID).Delete(&models.Data{})
	return result.RowsAffected, result.Error
}

// DeleteDataOlderThan deletes data records older than the specified time
func (r *DataRepository) DeleteDataOlderThan(ctx context.Context, deviceUUID string, olderThan time.Time) (int64, error) {
	query := r.db.WithContext(ctx).Where("timestamp < ?", olderThan)

	if deviceUUID != "" {
		query = query.Where("device_uuid = ?", deviceUUID)
	}

	result := query.Delete(&models.Data{})
	return result.RowsAffected, result.Error
}

// GetAggregatedDataByTimeWindow retrieves aggregated data for a specific device grouped by time window
func (r *DataRepository) GetAggregatedDataByTimeWindow(ctx context.Context, deviceUUID string, timeWindow string, startTime, endTime *time.Time) ([]models.DataAggregate, error) {
	// Validate timeWindow format (hour, day, week, month)
	validTimeWindows := map[string]bool{
		"hour":  true,
		"day":   true,
		"week":  true,
		"month": true,
	}

	if !validTimeWindows[timeWindow] {
		return nil, pkgErrors.NewBadRequestError("invalid time window: must be hour, day, week, or month")
	}

	// Build query
	query := r.db.WithContext(ctx).Model(&models.Data{}).Where("device_uuid = ?", deviceUUID)

	// Apply time range if provided
	if startTime != nil && endTime != nil {
		query = query.Where("timestamp BETWEEN ? AND ?", startTime, endTime)
	} else if startTime != nil {
		query = query.Where("timestamp >= ?", startTime)
	} else if endTime != nil {
		query = query.Where("timestamp <= ?", endTime)
	}

	// Define the date truncation format based on the time window
	var dateFormat string
	switch timeWindow {
	case "hour":
		dateFormat = "date_trunc('hour', timestamp)"
	case "day":
		dateFormat = "date_trunc('day', timestamp)"
	case "week":
		dateFormat = "date_trunc('week', timestamp)"
	case "month":
		dateFormat = "date_trunc('month', timestamp)"
	}

	// Run aggregation query
	var results []models.DataAggregate
	if err := query.Select(fmt.Sprintf(`
		%s as time_window,
		AVG(wind_speed) as avg_wind_speed,
		MAX(wind_speed) as max_wind_speed,
		MIN(wind_speed) as min_wind_speed,
		AVG(humidity) as avg_humidity,
		AVG(air_temperature) as avg_air_temperature,
		AVG(asphalt_temperature) as avg_asphalt_temperature,
		AVG(battery_level) as avg_battery_level,
		COUNT(*) as count,
		SUM(CASE WHEN icing = true THEN 1 ELSE 0 END) as icing_occurrences
	`, dateFormat)).
		Group("time_window").
		Order("time_window").
		Find(&results).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch aggregated data: %w", err)
	}

	return results, nil
}

// GetDataCountByTimeRange gets a count of data points over specified time ranges
func (r *DataRepository) GetDataCountByTimeRange(ctx context.Context, deviceUUID string) (*models.DataCountResponse, error) {
	now := time.Now()

	// Get counts for different time periods
	var hourCount, dayCount, weekCount, monthCount int64

	// Last hour
	hourAgo := now.Add(-1 * time.Hour)
	if err := r.db.WithContext(ctx).Model(&models.Data{}).
		Where("device_uuid = ? AND timestamp >= ?", deviceUUID, hourAgo).
		Count(&hourCount).Error; err != nil {
		return nil, err
	}

	// Last 24 hours
	dayAgo := now.Add(-24 * time.Hour)
	if err := r.db.WithContext(ctx).Model(&models.Data{}).
		Where("device_uuid = ? AND timestamp >= ?", deviceUUID, dayAgo).
		Count(&dayCount).Error; err != nil {
		return nil, err
	}

	// Last week
	weekAgo := now.Add(-7 * 24 * time.Hour)
	if err := r.db.WithContext(ctx).Model(&models.Data{}).
		Where("device_uuid = ? AND timestamp >= ?", deviceUUID, weekAgo).
		Count(&weekCount).Error; err != nil {
		return nil, err
	}

	// Last month
	monthAgo := now.Add(-30 * 24 * time.Hour)
	if err := r.db.WithContext(ctx).Model(&models.Data{}).
		Where("device_uuid = ? AND timestamp >= ?", deviceUUID, monthAgo).
		Count(&monthCount).Error; err != nil {
		return nil, err
	}

	return &models.DataCountResponse{
		LastHour:  hourCount,
		LastDay:   dayCount,
		LastWeek:  weekCount,
		LastMonth: monthCount,
	}, nil
}

// CreateWithTransaction creates a data record within an existing transaction
func (r *DataRepository) CreateWithTransaction(tx *gorm.DB, data *models.Data) error {
	return tx.Create(data).Error
}

// ExecuteInTransaction executes the given function within a transaction
func (r *DataRepository) ExecuteInTransaction(ctx context.Context, fn func(tx *gorm.DB) error) error {
	return r.db.WithContext(ctx).Transaction(fn)
}
