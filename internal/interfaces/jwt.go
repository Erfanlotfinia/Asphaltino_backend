package interfaces

import (
	"asphaltino_api/internal/domain/auth"
	"asphaltino_api/internal/models"
	"context"
	"time"
)

// IJWTManager defines the interface for JWT operations
type IJWTManager interface {
	GenerateToken(username string, tokenType string, expirationTime time.Time) (string, error)
	ValidateJWT(tokenString string) (*auth.Claims, error)
}

// IAuthUtilsService defines the interface for authentication utility functions
type IAuthUtilsService interface {
	ValidateUserCredentials(ctx context.Context, username, password string) (*models.User, error)
	SetJWTManager(jwtManager IJWTManager)
	ValidateToken(ctx context.Context, tokenString string) (*auth.Claims, error)
	ChangePassword(ctx context.Context, userUUID string, input models.PasswordChangeInput) error
}
