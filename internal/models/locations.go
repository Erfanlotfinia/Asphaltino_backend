package models

// Location represents a geographic location
type Location struct {
	BaseModel
	Latitude   float64 `gorm:"not null;check:latitude >= -90 AND latitude <= 90" json:"latitude"`
	Longitude  float64 `gorm:"not null;check:longitude >= -180 AND longitude <= 180" json:"longitude"`
	Address    string  `gorm:"size:500" json:"address"`
	DeviceUUID string  `gorm:"type:uuid;uniqueIndex;not null" json:"device_uuid"`
	Device     Device  `gorm:"foreignKey:DeviceUUID;references:UUID" json:"device,omitempty"`
}

func (location *Location) TableName() string {
	return "locations"
}

// LocationResponse represents the response data for a location
type LocationResponse struct {
	ID        uint    `json:"id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Address   string  `json:"address"`
}

// LocationInput represents the input data for creating a location
type LocationInput struct {
	Latitude   float64 `json:"latitude" binding:"required,gte=-90,lte=90"`
	Longitude  float64 `json:"longitude" binding:"required,gte=-180,lte=180"`
	Address    string  `json:"address" binding:"max=500"`
	DeviceUUID string  `json:"device_uuid,omitempty"`
}
