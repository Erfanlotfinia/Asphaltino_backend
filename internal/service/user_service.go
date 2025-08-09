package service

import (
	"asphaltino_api/internal/domain/user"
	"asphaltino_api/internal/interfaces"
	"asphaltino_api/internal/models"
	"asphaltino_api/internal/repository"
	"context"

	"github.com/google/uuid"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type userService struct {
	userRepo repository.UserRepository
}

// NewUserService creates a new user service
func NewUserService(userRepo repository.UserRepository) interfaces.IUserService {
	return &userService{
		userRepo: userRepo,
	}
}

// GetUser gets a user by UUID
func (s *userService) GetUser(ctx context.Context, uuidStr string) (*models.User, error) {
	userUUID, err := uuid.Parse(uuidStr)
	if err != nil {
		return nil, errors.New("invalid UUID format")
	}
	return s.userRepo.FindByUUID(ctx, userUUID)
}

// GetUsers gets users with filters
func (s *userService) GetUsers(ctx context.Context, filters *user.GetUsersFilter) (*user.GetUsersResponse, error) {
	users, err := s.userRepo.List(ctx, filters.Offset, filters.Limit)
	if err != nil {
		return nil, err
	}

	// Convert []*models.User to []*models.User for response
	usersList := make([]*models.User, len(users))
	copy(usersList, users)

	return &user.GetUsersResponse{
		Users: usersList,
		Total: len(users),
	}, nil
}

// CreateUser creates a new user
func (s *userService) CreateUser(ctx context.Context, input *user.CreateUserInput) (*models.User, error) {
	// Check if user already exists
	existingUser, err := s.userRepo.FindByEmail(ctx, input.Email)
	if err == nil && existingUser != nil {
		return nil, errors.New("user with this email already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Create user
	newUser := &models.User{
		Email:    input.Email,
		Password: string(hashedPassword),
		Name:     input.Name,
		Lastname: input.Lastname,
	}

	if err := s.userRepo.Create(ctx, newUser); err != nil {
		return nil, err
	}

	// Don't return the password
	newUser.Password = ""
	return newUser, nil
}

// UpdateUser updates a user
func (s *userService) UpdateUser(ctx context.Context, uuidStr string, input *user.UpdateUserInput) (*models.User, error) {
	userUUID, err := uuid.Parse(uuidStr)
	if err != nil {
		return nil, errors.New("invalid UUID format")
	}

	existingUser, err := s.userRepo.FindByUUID(ctx, userUUID)
	if err != nil {
		return nil, err
	}

	// Update fields if provided
	if input.Email != nil {
		existingUser.Email = *input.Email
	}
	if input.Name != nil {
		existingUser.Name = *input.Name
	}
	if input.Lastname != nil {
		existingUser.Lastname = *input.Lastname
	}

	if err := s.userRepo.Update(ctx, existingUser); err != nil {
		return nil, err
	}

	// Don't return the password
	existingUser.Password = ""
	return existingUser, nil
}

// DeleteUser deletes a user
func (s *userService) DeleteUser(ctx context.Context, uuidStr string) error {
	userUUID, err := uuid.Parse(uuidStr)
	if err != nil {
		return errors.New("invalid UUID format")
	}

	return s.userRepo.Delete(ctx, userUUID)
}

// ChangePassword changes a user's password
func (s *userService) ChangePassword(ctx context.Context, uuidStr string, input *user.ChangePasswordInput) error {
	userUUID, err := uuid.Parse(uuidStr)
	if err != nil {
		return errors.New("invalid UUID format")
	}

	existingUser, err := s.userRepo.FindByUUID(ctx, userUUID)
	if err != nil {
		return err
	}

	// Verify current password
	if err := bcrypt.CompareHashAndPassword([]byte(existingUser.Password), []byte(input.CurrentPassword)); err != nil {
		return errors.New("current password is incorrect")
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	existingUser.Password = string(hashedPassword)
	return s.userRepo.Update(ctx, existingUser)
}

// GetUserDevices gets devices for a user
func (s *userService) GetUserDevices(ctx context.Context, uuid string) ([]*models.Device, error) {
	// This would need to be implemented in the user repository
	// For now, return empty slice
	return []*models.Device{}, nil
}

// FindByUsername finds a user by username (email in this case)
func (s *userService) FindByUsername(ctx context.Context, username string) (*models.User, error) {
	return s.userRepo.FindByEmail(ctx, username)
}

// GetUserDashboard gets dashboard data for a user
func (s *userService) GetUserDashboard(ctx context.Context, userUUID string) (*user.DashboardResponse, error) {
	// Implementation would fetch various dashboard data
	return &user.DashboardResponse{
		TotalUsers:       0,
		ActiveUsers:      0,
		RecentUsers:      []*models.User{},
		UserStats:        make(map[string]int),
		UsersWithDevices: []user.UserWithDeviceResponse{},
	}, nil
}

// GetUserWithDevices gets a user with their devices
func (s *userService) GetUserWithDevices(ctx context.Context, userID int) (*user.UserWithDeviceResponse, error) {
	// Implementation would fetch user and their devices
	return &user.UserWithDeviceResponse{
		ID:      userID,
		Devices: []user.DeviceInfo{},
	}, nil
}
