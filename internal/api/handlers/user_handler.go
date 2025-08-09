package handlers

import (
	"asphaltino_api/internal/domain/user"
	"asphaltino_api/internal/interfaces"
	"asphaltino_api/internal/pkg/errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// UserHandler handles HTTP requests for users.
type UserHandler struct {
	userService interfaces.UserService
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(userService interfaces.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// GetUsers godoc
// @Summary Get users
// @Description Get users with optional filtering and pagination
// @Tags users
// @Accept json
// @Produce json
// @Security Authorization
// @Param username query string false "Filter by username"
// @Param email query string false "Filter by email"
// @Param limit query int false "Limit results (default: 50, max: 100)"
// @Param offset query int false "Offset results (default: 0)"
// @Success 200 {object} user.GetUsersResponse "Users retrieved successfully"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /users [get]
func (h *UserHandler) GetUsers(c *gin.Context) {
	filters := &user.GetUsersFilter{
		Username: c.Query("username"),
		Email:    c.Query("email"),
		Limit:    50,
		Offset:   0,
	}

	if limit := c.Query("limit"); limit != "" {
		if val, err := strconv.Atoi(limit); err == nil && val > 0 {
			filters.Limit = val
		}
	}

	if offset := c.Query("offset"); offset != "" {
		if val, err := strconv.Atoi(offset); err == nil && val >= 0 {
			filters.Offset = val
		}
	}

	response, err := h.userService.GetUsers(c.Request.Context(), filters)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetUser godoc
// @Summary Get user by UUID
// @Description Get detailed information about a specific user
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param uuid path string true "User UUID" format(uuid)
// @Success 200 {object} models.User "User found"
// @Failure 400 {object} map[string]string "Invalid UUID format"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "User not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/v1/users/{uuid} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		c.Error(errors.NewBadRequestError("uuid parameter is required"))
		return
	}

	user, err := h.userService.GetUser(c.Request.Context(), uuid)
	if err != nil {
		c.Error(err)
		return
	}

	// Don't return password hash
	user.Password = ""

	c.JSON(http.StatusOK, user)
}

// CreateUser godoc
// @Summary Create a new user
// @Description Create a new user account
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param user body user.CreateUserInput true "User creation data"
// @Success 201 {object} models.User "User created successfully"
// @Failure 400 {object} map[string]string "Invalid input"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/v1/users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var input user.CreateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(errors.NewBadRequestError(err.Error()))
		return
	}

	createdUser, err := h.userService.CreateUser(c.Request.Context(), &input)
	if err != nil {
		c.Error(err)
		return
	}

	// Don't return password hash
	createdUser.Password = ""

	c.JSON(http.StatusCreated, createdUser)
}

// UpdateUser godoc
// @Summary Update user information
// @Description Update a user's information
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param uuid path string true "User UUID" format(uuid)
// @Param user body user.UpdateUserInput true "User update data"
// @Success 200 {object} models.User "User updated successfully"
// @Failure 400 {object} map[string]string "Invalid input or UUID"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "User not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/v1/users/{uuid} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		c.Error(errors.NewBadRequestError("uuid parameter is required"))
		return
	}

	var input user.UpdateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(errors.NewBadRequestError(err.Error()))
		return
	}

	updatedUser, err := h.userService.UpdateUser(c.Request.Context(), uuid, &input)
	if err != nil {
		c.Error(err)
		return
	}

	// Don't return password hash
	updatedUser.Password = ""

	c.JSON(http.StatusOK, updatedUser)
}

// DeleteUser godoc
// @Summary Delete user
// @Description Permanently delete a user and all associated data
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param uuid path string true "User UUID" format(uuid)
// @Success 200 {object} map[string]string "User deleted successfully"
// @Failure 400 {object} map[string]string "Invalid UUID format"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "User not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/v1/users/{uuid} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		c.Error(errors.NewBadRequestError("uuid parameter is required"))
		return
	}

	err := h.userService.DeleteUser(c.Request.Context(), uuid)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User deleted successfully",
	})
}

// ChangePassword godoc
// @Summary Change user password
// @Description Change a user's password
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param uuid path string true "User UUID" format(uuid)
// @Param passwords body user.ChangePasswordInput true "Password change data"
// @Success 200 {object} map[string]string "Password changed successfully"
// @Failure 400 {object} map[string]string "Invalid input or UUID"
// @Failure 401 {object} map[string]string "Unauthorized or incorrect current password"
// @Failure 404 {object} map[string]string "User not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/v1/users/{uuid}/change-password [post]
func (h *UserHandler) ChangePassword(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		c.Error(errors.NewBadRequestError("uuid parameter is required"))
		return
	}

	var input user.ChangePasswordInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(errors.NewBadRequestError(err.Error()))
		return
	}

	err := h.userService.ChangePassword(c.Request.Context(), uuid, &input)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Password changed successfully",
	})
}

// GetUserDevices godoc
// @Summary Get user devices
// @Description Get all devices belonging to a user
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param uuid path string true "User UUID" format(uuid)
// @Success 200 {array} models.Device "User devices retrieved successfully"
// @Failure 400 {object} map[string]string "Invalid UUID format"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "User not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/v1/users/{uuid}/devices [get]
func (h *UserHandler) GetUserDevices(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		c.Error(errors.NewBadRequestError("uuid parameter is required"))
		return
	}

	devices, err := h.userService.GetUserDevices(c.Request.Context(), uuid)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, devices)
}
