package domain

// UserCreateDTO represents user registration data
type UserCreateDTO struct {
	Email    string `json:"email" binding:"required,email,max=255"`
	Password string `json:"password" binding:"required,min=8,max=128"`
	Name     string `json:"name" binding:"required,min=1,max=100"`
	Lastname string `json:"lastname" binding:"required,min=1,max=100"`
}

// UserLoginDTO represents user login data
type UserLoginDTO struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}
