package service

import (
	"asphaltino_api/internal/domain/data"
	"asphaltino_api/internal/interfaces"
	"asphaltino_api/internal/models"
	"asphaltino_api/internal/repository"
	"context"
	"time"

	"github.com/google/uuid"
)

type dataService struct {
	dataRepo     repository.DataRepository
	deviceRepo   repository.DeviceRepository
	locationRepo repository.LocationRepository
}

// NewDataService creates a new data service
func NewDataService(
	dataRepo repository.DataRepository,
	deviceRepo repository.DeviceRepository,
	locationRepo repository.LocationRepository,
) interfaces.IDataService {
	return &dataService{
		dataRepo:     dataRepo,
		deviceRepo:   deviceRepo,
		locationRepo: locationRepo,
	}
}

// CreateData creates a new data record
func (s *dataService) CreateData(ctx context.Context, input *data.CreateDataInput) (*models.Data, error) {
	// Verify device exists
	deviceUUID, err := uuid.Parse(input.DeviceUUID)
	if err != nil {
		return nil, err
	}
	_, err = s.deviceRepo.FindByUUID(ctx, deviceUUID)
	if err != nil {
		return nil, err
	}

	// Create data record
	newData := &models.Data{
		UUID:               uuid.New().String(),
		DeviceUUID:         input.DeviceUUID,
		WindSpeed:          input.WindSpeed,
		Icing:              input.Icing,
		AirHumidity:        input.AirHumidity,
		AirTemperature:     input.AirTemperature,
		AsphaltTemperature: input.AsphaltTemperature,
		BatteryLevel:       input.BatteryLevel,
		SignalStrength:     input.SignalStrength,
		OtherData:          input.OtherData,
		Timestamp:          time.Now(),
	}

	if err := s.dataRepo.Create(ctx, newData); err != nil {
		return nil, err
	}

	return newData, nil
}

// BulkCreateData creates multiple data records
func (s *dataService) BulkCreateData(ctx context.Context, inputs []*data.CreateDataInput) (*data.BulkCreateResponse, error) {
	var createdData []*models.Data
	var errors []error
	successCount := 0

	for _, input := range inputs {
		dataRecord, err := s.CreateData(ctx, input)
		if err != nil {
			errors = append(errors, err)
		} else {
			createdData = append(createdData, dataRecord)
			successCount++
		}
	}

	return &data.BulkCreateResponse{
		Data:         createdData,
		SuccessCount: successCount,
		Errors:       errors,
	}, nil
}

// GetData gets a data record by UUID
func (s *dataService) GetData(ctx context.Context, id string) (*models.Data, error) {
	parsedUUID, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}
	return s.dataRepo.FindByUUID(ctx, parsedUUID)
}

// GetLatestData gets the latest data for a device
func (s *dataService) GetLatestData(ctx context.Context, deviceUUID string) (*models.Data, error) {
	parsedUUID, err := uuid.Parse(deviceUUID)
	if err != nil {
		return nil, err
	}
	// This would need to be implemented in the data repository
	// For now, just try to find any data by device UUID
	return s.dataRepo.FindByUUID(ctx, parsedUUID)
}

// GetDataByDevice gets data for a device with query options
func (s *dataService) GetDataByDevice(ctx context.Context, deviceUUID string, opts *data.QueryOptions) (*data.ListResponse, error) {
	// This would need to be implemented in the data repository
	// For now, return empty response
	return &data.ListResponse{
		Data:    []*models.Data{},
		Total:   0,
		Limit:   opts.Limit,
		Offset:  opts.Offset,
		HasMore: false,
	}, nil
}

// GetDataStats gets statistics for data
func (s *dataService) GetDataStats(ctx context.Context, deviceUUID string, startTime, endTime *time.Time) (*data.StatsResponse, error) {
	// Implementation would calculate statistics
	return &data.StatsResponse{
		TotalRecords:    0,
		TodayRecords:    0,
		WeeklyRecords:   0,
		MonthlyRecords:  0,
		RecordsByDevice: make(map[string]int64),
		RecentActivity:  []data.ActivityLog{},
		Trends:          make(map[string]interface{}),
		AverageValues:   data.AverageMetrics{},
	}, nil
}

// DeleteData deletes a data record
func (s *dataService) DeleteData(ctx context.Context, uuidStr string) error {
	parsedUUID, err := uuid.Parse(uuidStr)
	if err != nil {
		return err
	}
	return s.dataRepo.Delete(ctx, parsedUUID)
}

// GetStats gets statistics for data (alias for GetDataStats)
func (s *dataService) GetStats(ctx context.Context, deviceUUID string, startTime, endTime *time.Time) (*data.StatsResponse, error) {
	return s.GetDataStats(ctx, deviceUUID, startTime, endTime)
}

// PurgeOldData purges old data records
func (s *dataService) PurgeOldData(ctx context.Context, deviceUUID string, olderThan time.Time) (int64, error) {
	// This would need to be implemented in the data repository
	// For now, return 0 as no records deleted
	return 0, nil
}
