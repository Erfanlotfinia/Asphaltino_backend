package service

import (
	"asphaltino_api/internal/domain/device"
	"asphaltino_api/internal/interfaces"
	"asphaltino_api/internal/models"
	"asphaltino_api/internal/repository"
	"asphaltino_api/internal/repository/postgres"
	"context"
	"errors"

	"github.com/google/uuid"
)

type deviceService struct {
	deviceRepo   repository.DeviceRepository
	locationRepo repository.LocationRepository
	authService  AuthService
}

// NewDeviceService creates a new device service
func NewDeviceService(
	deviceRepo *postgres.DeviceRepository,
	locationRepo *postgres.LocationRepository,
	authService AuthService,
) interfaces.IDeviceService {
	return &deviceService{
		deviceRepo:   deviceRepo,
		locationRepo: locationRepo,
		authService:  authService,
	}
}

// CreateDevice creates a new device
func (s *deviceService) CreateDevice(ctx context.Context, input *device.CreateDeviceInput, userUUID string) (*models.Device, error) {
	// Generate API key
	apiKey := s.authService.GenerateAPIKey()

	// Create device
	newDevice := &models.Device{
		UUID:     uuid.New().String(),
		Name:     input.Name,
		UserUUID: userUUID,
		ApiKey:   apiKey,
	}

	if err := s.deviceRepo.Create(ctx, newDevice); err != nil {
		return nil, err
	}

	// Create location if provided
	if input.Location != nil {
		location := &models.Location{
			DeviceUUID: newDevice.UUID,
			Latitude:   input.Location.Latitude,
			Longitude:  input.Location.Longitude,
			Address:    input.Location.Address,
		}
		if err := s.locationRepo.Create(ctx, location); err != nil {
			// Log error but don't fail device creation
		}
	}

	return newDevice, nil
}

// GetDevice gets a device by UUID
func (s *deviceService) GetDevice(ctx context.Context, id string) (*models.Device, error) {
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}
	return s.deviceRepo.FindByUUID(ctx, parsedID)
}

// GetDeviceByUserUUID gets a device by UUID and verifies it belongs to the user
func (s *deviceService) GetDeviceByUserUUID(ctx context.Context, deviceUUID, userUUID string) (*models.Device, error) {
	parsedUUID, err := uuid.Parse(deviceUUID)
	if err != nil {
		return nil, err
	}
	device, err := s.deviceRepo.FindByUUID(ctx, parsedUUID)
	if err != nil {
		return nil, err
	}

	if device.UserUUID != userUUID {
		return nil, errors.New("device not found or access denied")
	}

	return device, nil
}

// GetDevices gets all devices for a user
func (s *deviceService) GetDevices(ctx context.Context, userUUID string) ([]*models.Device, error) {
	// This would need to be implemented in the device repository
	// For now, return empty slice
	return []*models.Device{}, nil
}

// UpdateDevice updates a device
func (s *deviceService) UpdateDevice(ctx context.Context, uuidStr string, input *device.UpdateDeviceInput) (*models.Device, error) {
	parsedUUID, err := uuid.Parse(uuidStr)
	if err != nil {
		return nil, err
	}
	device, err := s.deviceRepo.FindByUUID(ctx, parsedUUID)
	if err != nil {
		return nil, err
	}

	// Update fields if provided
	if input.Name != nil {
		device.Name = *input.Name
	}

	if err := s.deviceRepo.Update(ctx, device); err != nil {
		return nil, err
	}

	// Update location if provided
	if input.Location != nil {
		location, err := s.locationRepo.FindByDeviceUUID(ctx, parsedUUID)
		if err != nil {
			// Create new location if it doesn't exist
			location = &models.Location{
				DeviceUUID: uuidStr,
				Latitude:   input.Location.Latitude,
				Longitude:  input.Location.Longitude,
				Address:    input.Location.Address,
			}
			s.locationRepo.Create(ctx, location)
		} else {
			// Update existing location
			location.Latitude = input.Location.Latitude
			location.Longitude = input.Location.Longitude
			location.Address = input.Location.Address
			s.locationRepo.Update(ctx, location)
		}
	}

	return device, nil
}

// DeleteDevice deletes a device
func (s *deviceService) DeleteDevice(ctx context.Context, uuidStr string) error {
	parsedUUID, err := uuid.Parse(uuidStr)
	if err != nil {
		return err
	}
	// Delete location first
	if err := s.locationRepo.Delete(ctx, parsedUUID); err != nil {
		return err
	}
	// Delete device
	return s.deviceRepo.Delete(ctx, parsedUUID)
}

func (s *deviceService) GenerateNewAPIKey(ctx context.Context, uuidStr string) (string, error) {
	parsedUUID, err := uuid.Parse(uuidStr)
	if err != nil {
		return "", err
	}
	device, err := s.deviceRepo.FindByUUID(ctx, parsedUUID)
	if err != nil {
		return "", err
	}

	newAPIKey := s.authService.GenerateAPIKey()
	device.ApiKey = newAPIKey

	if err := s.deviceRepo.Update(ctx, device); err != nil {
		return "", err
	}

	return newAPIKey, nil
}

// GetDeviceByAPIKey gets a device by API key
func (s *deviceService) GetDeviceByAPIKey(ctx context.Context, apiKey string) (*models.Device, error) {
	return s.deviceRepo.FindByAPIKey(ctx, apiKey)
}
