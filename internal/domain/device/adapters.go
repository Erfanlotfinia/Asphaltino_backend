package device

import "asphaltino_api/internal/models"

// ToCreateDeviceInput converts models.DeviceInput to domain CreateDeviceInput
func ToCreateDeviceInput(input models.DeviceInput) *CreateDeviceInput {
	return &CreateDeviceInput{
		Name: input.Name,
		Location: &LocationInput{
			Latitude:  input.Location.Latitude,
			Longitude: input.Location.Longitude,
			Address:   input.Location.Address,
		},
	}
}

// ToUpdateDeviceInput converts models.DeviceUpdateInput to domain UpdateDeviceInput
func ToUpdateDeviceInput(input models.DeviceUpdateInput) *UpdateDeviceInput {
	result := &UpdateDeviceInput{
		Name: input.Name,
	}

	if input.Location != nil {
		result.Location = &LocationInput{
			Latitude:  input.Location.Latitude,
			Longitude: input.Location.Longitude,
			Address:   input.Location.Address,
		}
	}

	return result
}

// FromDevice converts a domain device model to a general models.Device
func FromDevice(device *models.Device) *models.Device {
	return device
}

// FromDeviceList converts a list of domain device models to a list of general models.Device
func FromDeviceList(devices []*models.Device) []*models.Device {
	return devices
}
