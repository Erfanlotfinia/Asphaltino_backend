package middleware

import (
	"asphaltino_api/pkg/logger"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorMiddleware provides centralized error handling
type ErrorMiddleware struct {
	logger logger.Logger
}

// NewErrorMiddleware creates a new error middleware
func NewErrorMiddleware(logger logger.Logger) *ErrorMiddleware {
	return &ErrorMiddleware{
		logger: logger,
	}
}

// HandleErrors handles errors and provides consistent error responses
func (m *ErrorMiddleware) HandleErrors() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Check if there are any errors from handlers
		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			// Log the error
			m.logger.Error("Request error",
				logger.String("path", c.Request.URL.Path),
				logger.String("method", c.Request.Method),
				logger.Error(err))

			// Get request ID if available
			requestID, _ := c.Get("RequestID")

			// Determine error type and return appropriate response
			switch e := err.(type) {
			case *ValidationError:
				c.JSON(http.StatusBadRequest, gin.H{
					"code":       "validation_error",
					"message":    e.Error(),
					"details":    e.Details,
					"request_id": requestID,
				})
			case *AuthError:
				c.JSON(http.StatusUnauthorized, gin.H{
					"code":       "authentication_error",
					"message":    e.Error(),
					"request_id": requestID,
				})
			case *NotFoundError:
				c.JSON(http.StatusNotFound, gin.H{
					"code":       "not_found",
					"message":    e.Error(),
					"request_id": requestID,
				})
			default:
				// Generic error
				c.JSON(http.StatusInternalServerError, gin.H{
					"code":       "internal_error",
					"message":    "An internal server error occurred",
					"request_id": requestID,
				})
			}
		}
	}
}

// Common error types for consistent error handling

// ValidationError represents validation errors
type ValidationError struct {
	Message string            `json:"message"`
	Details map[string]string `json:"details"`
}

func (e *ValidationError) Error() string {
	return e.Message
}

// NewValidationError creates a new validation error
func NewValidationError(message string, details map[string]string) *ValidationError {
	return &ValidationError{
		Message: message,
		Details: details,
	}
}

// AuthError represents authentication errors
type AuthError struct {
	Message string `json:"message"`
}

func (e *AuthError) Error() string {
	return e.Message
}

// NewAuthError creates a new authentication error
func NewAuthError(message string) *AuthError {
	return &AuthError{
		Message: message,
	}
}

// NotFoundError represents not found errors
type NotFoundError struct {
	Message string `json:"message"`
	Entity  string `json:"entity"`
}

func (e *NotFoundError) Error() string {
	return e.Message
}

// NewNotFoundError creates a new not found error
func NewNotFoundError(entity, message string) *NotFoundError {
	return &NotFoundError{
		Message: message,
		Entity:  entity,
	}
}
