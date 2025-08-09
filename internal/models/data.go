package models

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Data represents sensor data from devices
type Data struct {
	BaseModel
	UUID               string    `gorm:"type:uuid;uniqueIndex;not null" json:"uuid"`
	DeviceUUID         string    `gorm:"type:uuid;not null;index" json:"device_uuid"`
	Device             Device    `gorm:"foreignKey:DeviceUUID;references:UUID" json:"device,omitempty"`
	Timestamp          time.Time `gorm:"not null;index" json:"timestamp"`
	WindSpeed          float64   `gorm:"not null;check:wind_speed >= 0" json:"wind_speed"`
	Icing              bool      `gorm:"not null" json:"icing"`
	AirHumidity        float64   `gorm:"not null;check:air_humidity >= 0 AND air_humidity <= 100" json:"air_humidity"`
	AirTemperature     float64   `gorm:"not null" json:"air_temperature"`
	AsphaltTemperature float64   `gorm:"not null" json:"asphalt_temperature"`
	BatteryLevel       float64   `gorm:"not null;check:battery_level >= 0 AND battery_level <= 100" json:"battery_level"`
	SignalStrength     int       `gorm:"not null" json:"signal_strength"`
	OtherData          string    `gorm:"type:text" json:"other_data,omitempty"`
}

func (data *Data) BeforeCreate(tx *gorm.DB) (err error) {
	if data.UUID == "" {
		data.UUID = uuid.New().String()
	}
	return
}

func (data *Data) TableName() string {
	return "sensor_data"
}

func (data *Data) ValidateUUIDs() error {
	if _, err := uuid.Parse(data.UUID); err != nil {
		return fmt.Errorf("invalid data UUID format: %w", err)
	}
	if _, err := uuid.Parse(data.DeviceUUID); err != nil {
		return fmt.Errorf("invalid device UUID format: %w", err)
	}
	return nil
}

// ToResponse converts Data to DataResponse
func (data *Data) ToResponse() DataResponse {
	return DataResponse{
		ID:                 data.ID,
		UUID:               data.UUID,
		Timestamp:          data.Timestamp,
		WindSpeed:          data.WindSpeed,
		Icing:              data.Icing,
		AirHumidity:        data.AirHumidity,
		AirTemperature:     data.AirTemperature,
		AsphaltTemperature: data.AsphaltTemperature,
		BatteryLevel:       data.BatteryLevel,
		SignalStrength:     data.SignalStrength,
		OtherData:          data.OtherData,
	}
}

// DataInput represents the input data for creating sensor data
type DataInput struct {
	DeviceUUID         string  `json:"device_uuid" binding:"required"`
	WindSpeed          float64 `json:"wind_speed" binding:"gte=0"`
	Icing              bool    `json:"icing"`
	AirHumidity        float64 `json:"air_humidity" binding:"gte=0,lte=100"`
	AirTemperature     float64 `json:"air_temperature"`
	AsphaltTemperature float64 `json:"asphalt_temperature"`
	Latitude           float64 `json:"latitude" binding:"gte=-90,lte=90"`
	Longitude          float64 `json:"longitude" binding:"gte=-180,lte=180"`
	BatteryLevel       float64 `json:"battery_level" binding:"gte=0,lte=100"`
	SignalStrength     int     `json:"signal_strength"`
	OtherData          string  `json:"other_data"`
}
