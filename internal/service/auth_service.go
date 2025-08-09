package service

import (
	"asphaltino_api/config"
	"asphaltino_api/internal/domain"
	"asphaltino_api/internal/domain/auth"
	"asphaltino_api/internal/models"
	"asphaltino_api/internal/repository"
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(ctx context.Context, dto domain.UserCreateDTO) (*models.User, error)
	Login(ctx context.Context, input auth.LoginInput) (*auth.TokenResponse, error)
	RefreshToken(ctx context.Context, refreshToken string) (newAccessToken, newRefreshToken string, err error)
	ValidateToken(ctx context.Context, token string) (*auth.Claims, error)
	GenerateAPIKey() string
	ValidateAPIKey(ctx context.Context, apiKey string) (*models.Device, error)
	Logout(ctx context.Context, accessToken, refreshToken string) error
}

type authService struct {
	userRepo   repository.UserRepository
	tokenRepo  repository.TokenRepository
	deviceRepo repository.DeviceRepository
	config     *config.Config
}

// NewAuthService creates a new authentication service
func NewAuthService(
	userRepo repository.UserRepository,
	tokenRepo repository.TokenRepository,
	deviceRepo repository.DeviceRepository,
	config *config.Config,
) AuthService {
	return &authService{
		userRepo:   userRepo,
		tokenRepo:  tokenRepo,
		deviceRepo: deviceRepo,
		config:     config,
	}
}

// Register registers a new user
func (s *authService) Register(ctx context.Context, dto domain.UserCreateDTO) (*models.User, error) {
	// Check if user already exists
	existingUser, err := s.userRepo.FindByEmail(ctx, dto.Email)
	if err == nil && existingUser != nil {
		return nil, errors.New("user with this email already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(dto.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Create user
	user := &models.User{
		Email:    dto.Email,
		Password: string(hashedPassword),
		Name:     dto.Name,
		Lastname: dto.Lastname,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	// Don't return the password
	user.Password = ""
	return user, nil
}

// Login logs in a user with the new interface
func (s *authService) Login(ctx context.Context, input auth.LoginInput) (*auth.TokenResponse, error) {
	user, err := s.userRepo.FindByEmail(ctx, input.Username)
	if err != nil {
		return nil, errors.New("invalid username or password")
	}

	// Compare passwords
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		return nil, errors.New("invalid username or password")
	}

	// Generate tokens using UUID from user
	userUUID, err := uuid.Parse(user.UUID)
	if err != nil {
		return nil, errors.New("invalid user UUID")
	}

	accessToken, refreshToken, err := s.generateTokens(ctx, userUUID)
	if err != nil {
		return nil, err
	}

	return &auth.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// RefreshToken refreshes an access token
func (s *authService) RefreshToken(ctx context.Context, refreshToken string) (string, string, error) {
	userID, err := s.tokenRepo.GetUserIDByRefreshToken(ctx, refreshToken)
	if err != nil {
		return "", "", errors.New("invalid refresh token")
	}

	// Generate new tokens
	return s.generateTokens(ctx, userID)
}

// ValidateToken validates a JWT token and returns claims
func (s *authService) ValidateToken(ctx context.Context, tokenString string) (*auth.Claims, error) {
	userID, err := s.tokenRepo.GetUserIDByAccessToken(ctx, tokenString)
	if err != nil {
		return nil, err
	}

	return &auth.Claims{
		UserUUID: userID.String(),
		Subject:  userID.String(),
	}, nil
}

// GenerateAPIKey generates a new API key for a device
func (s *authService) GenerateAPIKey() string {
	return uuid.New().String()
}

// ValidateAPIKey validates an API key
func (s *authService) ValidateAPIKey(ctx context.Context, apiKey string) (*models.Device, error) {
	return s.deviceRepo.FindByAPIKey(ctx, apiKey)
}

// Logout logs out a user with the new interface
func (s *authService) Logout(ctx context.Context, accessToken, refreshToken string) error {
	// Implement logout logic here
	// This could involve:
	// - Adding token to blacklist
	// - Invalidating session
	// - Clearing cache

	// For now, return nil (successful logout)
	// You may want to implement token blacklisting
	return nil
}

// generateTokens generates new access and refresh tokens
func (s *authService) generateTokens(ctx context.Context, userID uuid.UUID) (string, string, error) {
	// Generate access token
	accessTokenClaims := jwt.MapClaims{
		"sub": userID.String(),
		"exp": time.Now().Add(s.config.AccessTokenTTL).Unix(),
		"iat": time.Now().Unix(),
		"typ": "access",
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessTokenClaims)
	accessTokenString, err := accessToken.SignedString([]byte(s.config.JWTSecret))
	if err != nil {
		return "", "", err
	}

	// Generate refresh token
	refreshTokenClaims := jwt.MapClaims{
		"sub": userID.String(),
		"exp": time.Now().Add(s.config.RefreshTokenTTL).Unix(),
		"iat": time.Now().Unix(),
		"typ": "refresh",
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshTokenClaims)
	refreshTokenString, err := refreshToken.SignedString([]byte(s.config.JWTSecret))
	if err != nil {
		return "", "", err
	}

	// Store tokens
	if err := s.tokenRepo.StoreAccessToken(ctx, userID, accessTokenString, s.config.AccessTokenTTL); err != nil {
		return "", "", err
	}

	if err := s.tokenRepo.StoreRefreshToken(ctx, userID, refreshTokenString, s.config.RefreshTokenTTL); err != nil {
		return "", "", err
	}

	return accessTokenString, refreshTokenString, nil
}
