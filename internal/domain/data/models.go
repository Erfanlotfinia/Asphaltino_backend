package data

import (
	"asphaltino_api/internal/models"
	"time"
)

// CreateDataInput represents the input for creating data records
type CreateDataInput struct {
	DeviceUUID         string  `json:"device_uuid" binding:"required"`
	WindSpeed          float64 `json:"wind_speed"`
	Icing              bool    `json:"icing"`
	AirHumidity        float64 `json:"air_humidity"`
	AirTemperature     float64 `json:"air_temperature"`
	AsphaltTemperature float64 `json:"asphalt_temperature"`
	BatteryLevel       float64 `json:"battery_level"`
	SignalStrength     int     `json:"signal_strength"`
	Latitude           float64 `json:"latitude"`
	Longitude          float64 `json:"longitude"`
	OtherData          string  `json:"other_data"`
}

// QueryOptions represents options for querying data
type QueryOptions struct {
	Limit     int        `json:"limit"`
	Offset    int        `json:"offset"`
	OrderBy   string     `json:"order_by"`
	OrderDesc bool       `json:"order_desc"`
	StartTime *time.Time `json:"start_time,omitempty"`
	EndTime   *time.Time `json:"end_time,omitempty"`
}

// BulkCreateResponse represents the response for bulk data creation
type BulkCreateResponse struct {
	Data         []*models.Data `json:"data"`
	SuccessCount int            `json:"success_count"`
	Errors       []error        `json:"errors,omitempty"`
}

// ListResponse represents a paginated list of data records
type ListResponse struct {
	Data    []*models.Data `json:"data"`
	Total   int64          `json:"total"`
	Limit   int            `json:"limit"`
	Offset  int            `json:"offset"`
	HasMore bool           `json:"has_more"`
}

// StatsResponse represents statistical data about the system
type StatsResponse struct {
	TotalRecords    int64                  `json:"total_records"`
	TodayRecords    int64                  `json:"today_records"`
	WeeklyRecords   int64                  `json:"weekly_records"`
	MonthlyRecords  int64                  `json:"monthly_records"`
	RecordsByDevice map[string]int64       `json:"records_by_device"`
	RecentActivity  []ActivityLog          `json:"recent_activity"`
	Trends          map[string]interface{} `json:"trends"`
	AverageValues   AverageMetrics         `json:"average_values"`
}

// ActivityLog represents a log entry for system activity
type ActivityLog struct {
	ID        int       `json:"id"`
	Action    string    `json:"action"`
	DeviceID  string    `json:"device_id"`
	Timestamp time.Time `json:"timestamp"`
	Details   string    `json:"details"`
}

// AverageMetrics represents average values of sensor data
type AverageMetrics struct {
	WindSpeed          float64 `json:"wind_speed"`
	AirHumidity        float64 `json:"air_humidity"`
	AirTemperature     float64 `json:"air_temperature"`
	AsphaltTemperature float64 `json:"asphalt_temperature"`
	BatteryLevel       float64 `json:"battery_level"`
	SignalStrength     float64 `json:"signal_strength"`
}
