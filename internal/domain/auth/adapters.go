package auth

import "asphaltino_api/internal/models"

// ToRegisterInput converts models.UserInput to domain RegisterInput
func ToRegisterInput(input models.UserInput) *RegisterInput {
	return &RegisterInput{
		Username: input.Username,
		Email:    input.Email,
		Name:     input.Name,
		Lastname: input.Lastname,
		Password: input.Password,
	}
}

// ToLoginInput converts models.LoginInput to domain LoginInput
func ToLoginInput(input models.LoginInput) *LoginInput {
	return &LoginInput{
		Username: input.Username,
		Password: input.Password,
	}
}

// FromTokenResponse converts domain response to models response
func FromTokenResponse(response *TokenResponse) *models.TokenDetails {
	return &models.TokenDetails{
		AccessToken:           response.AccessToken,
		RefreshToken:          response.RefreshToken,
		AccessTokenExpiresAt:  response.AccessTokenExpiresAt,
		RefreshTokenExpiresAt: response.RefreshTokenExpiresAt,
	}
}
