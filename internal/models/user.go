package models

import (
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User represents a user in the system
type User struct {
	BaseModel
	Username string   `gorm:"uniqueIndex;not null;size:100" json:"username"`
	Email    string   `gorm:"uniqueIndex;not null;size:255" json:"email"`
	Password string   `gorm:"not null" json:"password"`
	UUID     string   `gorm:"type:uuid;uniqueIndex;not null" json:"uuid"`
	Name     string   `gorm:"size:100" json:"name"`
	Lastname string   `gorm:"size:100" json:"lastname"`
	UserCode string   `gorm:"uniqueIndex;size:50" json:"user_code"`
	Devices  []Device `gorm:"foreignKey:UserUUID;references:UUID" json:"devices,omitempty"`
}

func (user *User) BeforeCreate(tx *gorm.DB) (err error) {
	if user.UUID == "" {
		user.UUID = uuid.New().String()
	}
	return
}

func (user *User) TableName() string {
	return "users"
}

func (user *User) ValidateUUID() error {
	if _, err := uuid.Parse(user.UUID); err != nil {
		return fmt.Errorf("invalid user UUID format: %w", err)
	}
	return nil
}

// ToResponse converts User to UserResponse
func (u *User) ToResponse() UserResponse {
	return UserResponse{
		ID:       u.ID,
		UUID:     u.UUID,
		Username: u.Username,
		Email:    u.Email,
		Name:     u.Name,
		Lastname: u.Lastname,
		UserCode: u.UserCode,
	}
}

// UserResponse represents a user without sensitive data
type UserResponse struct {
	ID       uint   `json:"id"`
	UUID     string `json:"uuid"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Lastname string `json:"lastname"`
	UserCode string `json:"user_code"`
}

// UserInput represents data needed to create a user
type UserInput struct {
	Username string `json:"username" binding:"required,min=3,max=100"`
	Email    string `json:"email" binding:"required,email,max=255"`
	Password string `json:"password" binding:"required,min=8,max=128"`
	Name     string `json:"name" binding:"required,min=1,max=100"`
	Lastname string `json:"lastname" binding:"required,min=1,max=100"`
	UserCode string `json:"userCode" binding:"omitempty,max=50"`
}

// UserUpdateInput represents data needed to update a user
type UserUpdateInput struct {
	Name     *string `json:"name" binding:"omitempty,min=1,max=100"`
	Lastname *string `json:"lastname" binding:"omitempty,min=1,max=100"`
	UserCode *string `json:"userCode" binding:"omitempty,max=50"`
	Email    *string `json:"email" binding:"omitempty,email,max=255"`
}

// LoginInput represents login credentials
type LoginInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// PasswordChangeInput represents password change data
type PasswordChangeInput struct {
	CurrentPassword string `json:"currentPassword" binding:"required"`
	NewPassword     string `json:"newPassword" binding:"required,min=8,max=128"`
}
