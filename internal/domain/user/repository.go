package user

import (
	"asphaltino_api/internal/models"
	"context"
)

// Repository defines the interface for user data access
type Repository interface {
	FindAll(ctx context.Context, filters *GetUsersFilter) ([]*models.User, int64, error)
	FindByUUID(ctx context.Context, uuid string) (*models.User, error)
	FindByUsername(ctx context.Context, username string) (*models.User, error)
	FindByUsernameOrEmail(ctx context.Context, username, email string) (*models.User, error)
	Create(ctx context.Context, user *models.User) error
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, uuid string) (int64, error)
	UpdatePassword(ctx context.Context, uuid string, hashedPassword string) error
	GetUserDevices(ctx context.Context, uuid string) ([]*models.Device, error)
}
