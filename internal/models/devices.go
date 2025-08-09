package models

import (
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Device represents an IoT device in the system
type Device struct {
	BaseModel
	UUID     string `gorm:"type:uuid;uniqueIndex;not null" json:"uuid"`
	Name     string `gorm:"not null;size:255" json:"name"`
	ApiKey   string `gorm:"uniqueIndex;not null;size:255" json:"-"`
	UserUUID string `gorm:"type:uuid;not null;index" json:"user_uuid"`
	User     User   `gorm:"foreignKey:UserUUID;references:UUID" json:"user,omitempty"`
	SubID    string `gorm:"uniqueIndex;not null;size:255" json:"sub_id"`
	Data     []Data `gorm:"foreignKey:DeviceUUID;references:UUID" json:"data,omitempty"`

	Location *Location `gorm:"foreignKey:DeviceUUID;references:UUID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"location,omitempty"`
}

func (device *Device) BeforeCreate(tx *gorm.DB) (err error) {
	if device.UUID == "" {
		device.UUID = uuid.New().String()
	}
	if device.ApiKey == "" {
		device.ApiKey = uuid.New().String()
	}
	return
}

func (device *Device) TableName() string {
	return "devices"
}

func (d *Device) ValidateUUID() error {
	if _, err := uuid.Parse(d.UUID); err != nil {
		return fmt.Errorf("invalid device UUID format: %w", err)
	}
	return nil
}

// ToResponse converts Device to DeviceResponse
func (d *Device) ToResponse() DeviceResponse {
	resp := DeviceResponse{
		ID:    d.ID,
		UUID:  d.UUID,
		Name:  d.Name,
		SubID: d.SubID,
	}
	if d.Location != nil {
		resp.Location = &LocationResponse{
			ID:        d.Location.ID,
			Latitude:  d.Location.Latitude,
			Longitude: d.Location.Longitude,
			Address:   d.Location.Address,
		}
	}
	return resp
}

// DeviceResponse represents the response data for a device
type DeviceResponse struct {
	ID       uint              `json:"id"`
	UUID     string            `json:"uuid"`
	Name     string            `json:"name"`
	SubID    string            `json:"sub_id"`
	Location *LocationResponse `json:"location,omitempty"`
	ApiKey   string            `json:"api_key,omitempty"` // Only included on creation
}

// DeviceInput represents the input data for creating a device
type DeviceInput struct {
	Name     string        `json:"name" binding:"required,min=1,max=255"`
	Location LocationInput `json:"location" binding:"required"`
}

// DeviceUpdateInput represents the input data for updating a device
type DeviceUpdateInput struct {
	Name     *string        `json:"name" binding:"omitempty,min=1,max=255"`
	Location *LocationInput `json:"location" binding:"omitempty"`
}
