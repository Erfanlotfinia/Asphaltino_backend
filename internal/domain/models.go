package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User represents a system user
type User struct {
	ID        uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Email     string         `json:"email" gorm:"unique;not null"`
	Password  string         `json:"-" gorm:"not null"`
	Name      string         `json:"name"`
	Lastname  string         `json:"lastname"`
	Role      string         `json:"role" gorm:"default:'user'"`
	Verified  bool           `json:"verified" gorm:"default:false"`
	LastLogin *time.Time     `json:"last_login,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
	Devices   []Device       `json:"devices,omitempty" gorm:"foreignKey:UserID"`
}

// Device represents an IoT device
type Device struct {
	ID          uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID      uuid.UUID      `json:"user_id" gorm:"type:uuid;not null"`
	Name        string         `json:"name" gorm:"not null"`
	DeviceType  string         `json:"device_type" gorm:"not null"`
	APIKey      string         `json:"-" gorm:"unique;not null"`
	IsActive    bool           `json:"is_active" gorm:"default:true"`
	LastSeen    *time.Time     `json:"last_seen,omitempty"`
	Location    *Location      `json:"location,omitempty" gorm:"foreignKey:DeviceID"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
	DataRecords []Data         `json:"data_records,omitempty" gorm:"foreignKey:DeviceID"`
}

// Location represents a device's geographical location
type Location struct {
	ID        uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	DeviceID  uuid.UUID      `json:"device_id" gorm:"type:uuid;unique;not null"`
	Latitude  float64        `json:"latitude" gorm:"not null"`
	Longitude float64        `json:"longitude" gorm:"not null"`
	Altitude  float64        `json:"altitude"`
	Address   string         `json:"address"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// Data represents sensor data from a device
type Data struct {
	ID                 uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	DeviceID           uuid.UUID      `json:"device_id" gorm:"type:uuid;not null"`
	WindSpeed          float64        `json:"wind_speed"`
	Icing              bool           `json:"icing"`
	AirHumidity        float64        `json:"air_humidity"`
	AirTemperature     float64        `json:"air_temperature"`
	AsphaltTemperature float64        `json:"asphalt_temperature"`
	BatteryLevel       float64        `json:"battery_level"`
	SignalStrength     int            `json:"signal_strength"`
	Latitude           float64        `json:"latitude"`
	Longitude          float64        `json:"longitude"`
	OtherData          string         `json:"other_data" gorm:"type:jsonb"`
	Timestamp          time.Time      `json:"timestamp" gorm:"not null"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `json:"-" gorm:"index"`
}
