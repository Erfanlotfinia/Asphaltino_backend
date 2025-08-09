package repositories

import (
	"asphaltino_api/internal/domain/user"
	"asphaltino_api/internal/models"
	"asphaltino_api/internal/pkg/errors"
	"context"
	stdErrors "errors"

	"gorm.io/gorm"
)

// UserRepository implements user domain repository
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new UserRepository
func NewUserRepository(db *gorm.DB) user.Repository {
	return &UserRepository{db: db}
}

// FindAll retrieves users with filters and pagination
func (r *UserRepository) FindAll(ctx context.Context, filters *user.GetUsersFilter) ([]*models.User, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.User{})

	// Apply filters
	if filters.Username != "" {
		query = query.Where("username ILIKE ?", "%"+filters.Username+"%")
	}
	if filters.Email != "" {
		query = query.Where("email ILIKE ?", "%"+filters.Email+"%")
	}

	// Get total count
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	var users []*models.User
	if err := query.Offset(filters.Offset).Limit(filters.Limit).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// FindByUUID retrieves a user by UUID
func (r *UserRepository) FindByUUID(ctx context.Context, uuid string) (*models.User, error) {
	var user models.User
	if err := r.db.WithContext(ctx).Where("uuid = ?", uuid).First(&user).Error; err != nil {
		if stdErrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NewNotFoundError("user not found")
		}
		return nil, err
	}
	return &user, nil
}

// FindByUsername retrieves a user by username
func (r *UserRepository) FindByUsername(ctx context.Context, username string) (*models.User, error) {
	var user models.User
	if err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error; err != nil {
		if stdErrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NewNotFoundError("user not found")
		}
		return nil, err
	}
	return &user, nil
}

// FindByUsernameOrEmail retrieves a user by username or email
func (r *UserRepository) FindByUsernameOrEmail(ctx context.Context, username, email string) (*models.User, error) {
	var user models.User
	if err := r.db.WithContext(ctx).Where("username = ? OR email = ?", username, email).First(&user).Error; err != nil {
		if stdErrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NewNotFoundError("user not found")
		}
		return nil, err
	}
	return &user, nil
}

// Create creates a new user
func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// Update updates an existing user
func (r *UserRepository) Update(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Save(user).Error
}

// Delete deletes a user by UUID
func (r *UserRepository) Delete(ctx context.Context, uuid string) (int64, error) {
	result := r.db.WithContext(ctx).Where("uuid = ?", uuid).Delete(&models.User{})
	return result.RowsAffected, result.Error
}

// UpdatePassword updates a user's password
func (r *UserRepository) UpdatePassword(ctx context.Context, uuid string, hashedPassword string) error {
	return r.db.WithContext(ctx).Model(&models.User{}).Where("uuid = ?", uuid).Update("password", hashedPassword).Error
}

// GetUserDevices retrieves all devices for a user
func (r *UserRepository) GetUserDevices(ctx context.Context, uuid string) ([]*models.Device, error) {
	var devices []*models.Device
	if err := r.db.WithContext(ctx).Preload("Location").Where("user_uuid = ?", uuid).Find(&devices).Error; err != nil {
		return nil, err
	}
	return devices, nil
}
