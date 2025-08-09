package models

import "time"

// DataListResponse provides paginated data response
type DataListResponse struct {
	Data    []*Data `json:"data"`
	Total   int64   `json:"total"`
	Limit   int     `json:"limit"`
	Offset  int     `json:"offset"`
	HasMore bool    `json:"has_more"`
}

// DataStatsResponse provides statistical data
type DataStatsResponse struct {
	Count              int64      `json:"count"`
	AvgWindSpeed       float64    `json:"avg_wind_speed"`
	MaxWindSpeed       float64    `json:"max_wind_speed"`
	MinWindSpeed       float64    `json:"min_wind_speed"`
	AvgHumidity        float64    `json:"avg_humidity"`
	AvgAirTemperature  float64    `json:"avg_air_temperature"`
	AvgAsphaltTemp     float64    `json:"avg_asphalt_temperature"`
	AvgBatteryLevel    float64    `json:"avg_battery_level"`
	IcingOccurrences   int64      `json:"icing_occurrences"`
	MaintenanceNeeded  int64      `json:"maintenance_needed_count"`
	LastDataTimestamp  *time.Time `json:"last_data_timestamp"`
	FirstDataTimestamp *time.Time `json:"first_data_timestamp"`
}

// BulkCreateResponse provides bulk creation results
type BulkCreateResponse struct {
	Data         []*Data  `json:"data"`
	SuccessCount int      `json:"success_count"`
	Errors       []string `json:"errors,omitempty"`
}

// DataCountResponse provides counts of data points over different time ranges
type DataCountResponse struct {
	LastHour  int64 `json:"last_hour"`
	LastDay   int64 `json:"last_day"`
	LastWeek  int64 `json:"last_week"`
	LastMonth int64 `json:"last_month"`
}

// DataResponse represents the response data for sensor data
type DataResponse struct {
	ID                 uint      `json:"id"`
	UUID               string    `json:"uuid"`
	Timestamp          time.Time `json:"timestamp"`
	WindSpeed          float64   `json:"wind_speed"`
	Icing              bool      `json:"icing"`
	AirHumidity        float64   `json:"air_humidity"`
	AirTemperature     float64   `json:"air_temperature"`
	AsphaltTemperature float64   `json:"asphalt_temperature"`
	BatteryLevel       float64   `json:"battery_level"`
	SignalStrength     int       `json:"signal_strength"`
	OtherData          string    `json:"other_data,omitempty"`
}
