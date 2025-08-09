package user

import (
	"time"

	"asphaltino_api/internal/models"
)

// UpdateUserInput represents input for updating a user
type UpdateUserInput struct {
	Email    *string `json:"email,omitempty"`
	Name     *string `json:"name,omitempty"`
	Lastname *string `json:"lastname,omitempty"`
}

// ChangePasswordInput represents input for changing a user's password
type ChangePasswordInput struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8"`
}

// GetUsersFilter represents filtering options for user listings
type GetUsersFilter struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Limit    int    `json:"limit"`
	Offset   int    `json:"offset"`
}

// CreateUserInput represents input for creating a new user
type CreateUserInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Name     string `json:"name" binding:"required"`
	Lastname string `json:"lastname" binding:"required"`
}

// GetUsersResponse represents the response for getting users
type GetUsersResponse struct {
	Users []*models.User `json:"users"`
	Total int            `json:"total"`
}

// UserWithDeviceResponse represents a user with their associated devices
type UserWithDeviceResponse struct {
	ID        int          `json:"id"`
	Email     string       `json:"email"`
	Name      string       `json:"name"`
	Lastname  string       `json:"lastname"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
	Devices   []DeviceInfo `json:"devices"`
}

// DashboardResponse represents dashboard data for users
type DashboardResponse struct {
	TotalUsers       int                      `json:"total_users"`
	ActiveUsers      int                      `json:"active_users"`
	RecentUsers      []*models.User           `json:"recent_users"`
	UserStats        map[string]int           `json:"user_stats"`
	UsersWithDevices []UserWithDeviceResponse `json:"users_with_devices"`
}

// DeviceInfo represents device information for a user
type DeviceInfo struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Type   string `json:"type"`
	Status string `json:"status"`
	UserID int    `json:"user_id"`
}
