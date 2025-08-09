package user

import (
	"asphaltino_api/internal/domain"
	"asphaltino_api/internal/models"
)

// ToUpdateUserInput converts models.UserUpdateInput to domain UpdateUserInput
func ToUpdateUserInput(input models.UserUpdateInput) *UpdateUserInput {
	return &UpdateUserInput{
		Email:    input.Email,
		Name:     input.Name,
		Lastname: input.Lastname,
	}
}

// ToChangePasswordInput converts old format to domain ChangePasswordInput
func ToChangePasswordInput(currentPassword, newPassword string) *ChangePasswordInput {
	return &ChangePasswordInput{
		CurrentPassword: currentPassword,
		NewPassword:     newPassword,
	}
}

// ToGetUsersFilter creates a filter from query parameters
func ToGetUsersFilter(limit, offset int) *GetUsersFilter {
	if limit <= 0 {
		limit = 50
	}
	return &GetUsersFilter{
		Limit:  limit,
		Offset: offset,
	}
}

// ToCreateUserInput converts domain.UserCreateDTO to domain CreateUserInput
func ToCreateUserInput(input domain.UserCreateDTO) *CreateUserInput {
	return &CreateUserInput{
		Email:    input.Email,
		Password: input.Password,
		Name:     input.Name,
		Lastname: input.Lastname,
	}
}

// FromUser converts a domain user model to a general models.User
func FromUser(user *models.User) *models.User {
	return user
}

// FromUserList converts a list of domain user models to a list of general models.User
func FromUserList(users []*models.User) []*models.User {
	return users
}
