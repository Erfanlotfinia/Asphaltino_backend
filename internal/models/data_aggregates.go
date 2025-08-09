package models

import "time"

// DataAggregate represents aggregated data by time window
type DataAggregate struct {
	TimeWindow            time.Time `json:"time_window"`
	AvgWindSpeed          float64   `json:"avg_wind_speed"`
	MaxWindSpeed          float64   `json:"max_wind_speed"`
	MinWindSpeed          float64   `json:"min_wind_speed"`
	AvgHumidity           float64   `json:"avg_humidity"`
	AvgAirTemperature     float64   `json:"avg_air_temperature"`
	AvgAsphaltTemperature float64   `json:"avg_asphalt_temperature"`
	AvgBatteryLevel       float64   `json:"avg_battery_level"`
	Count                 int64     `json:"count"`
	IcingOccurrences      int64     `json:"icing_occurrences"`
}
