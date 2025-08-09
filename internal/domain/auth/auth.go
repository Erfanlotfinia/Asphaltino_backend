package auth

import (
	"asphaltino_api/internal/models"
	"context"
	"time"
)

// Claims represents JWT claims
type Claims struct {
	UserUUID  string
	Username  string
	Role      string
	Subject   string
	IssuedAt  int64
	ExpiresAt int64
}

// LoginInput represents login credentials
type LoginInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// RegisterInput represents registration data
type RegisterInput struct {
	Username string `json:"username" binding:"required,min=3,max=100"`
	Email    string `json:"email" binding:"required,email,max=255"`
	Password string `json:"password" binding:"required,min=8,max=128"`
	Name     string `json:"name" binding:"required,max=100"`
	Lastname string `json:"lastname" binding:"required,max=100"`
}

// TokenResponse represents authentication tokens
type TokenResponse struct {
	AccessToken           string    `json:"access_token"`
	RefreshToken          string    `json:"refresh_token"`
	AccessTokenExpiresAt  time.Time `json:"access_token_expires_at"`
	RefreshTokenExpiresAt time.Time `json:"refresh_token_expires_at"`
	UserUUID              string    `json:"user_uuid"`
}

// Service defines the authentication service interface
type Service interface {
	Login(ctx context.Context, input LoginInput) (*TokenResponse, error)
	Register(ctx context.Context, input RegisterInput) (*models.User, error)
	ValidateToken(ctx context.Context, token string) (*Claims, error)
	RefreshToken(ctx context.Context, refreshToken string) (*TokenResponse, error)
	Logout(ctx context.Context, accessToken, refreshToken string) error
	ValidateAPIKey(ctx context.Context, apiKey string) (*models.Device, error)
}
