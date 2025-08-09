package errors

import "fmt"

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Error implements the error interface
func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error for field '%s': %s", e.Field, e.Message)
}

// NewValidationError creates a new validation error
func NewValidationError(field, message string) error {
	return &ValidationError{
		Field:   field,
		Message: message,
	}
}

// BusinessError represents a business logic error
type BusinessError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Error implements the error interface
func (e *BusinessError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// NewBusinessError creates a new business error
func NewBusinessError(code, message string) error {
	return &BusinessError{
		Code:    code,
		Message: message,
	}
}

// HTTPError represents an HTTP error with status code
type HTTPError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Error implements the error interface
func (e *HTTPError) Error() string {
	return fmt.Sprintf("HTTP %d: %s", e.Code, e.Message)
}

// NewHTTPError creates a new HTTP error
func NewHTTPError(code int, message string) error {
	return &HTTPError{
		Code:    code,
		Message: message,
	}
}

// Convenience functions for common HTTP errors
func NewBadRequestError(message string) error {
	return NewHTTPError(400, message)
}

func NewUnauthorizedError(message string) error {
	return NewHTTPError(401, message)
}

func NewNotFoundError(message string) error {
	return NewHTTPError(404, message)
}

func NewConflictError(message string) error {
	return NewHTTPError(409, message)
}

func NewInternalServerError(message string) error {
	return NewHTTPError(500, message)
}

func NewServiceUnavailableError(message string) error {
	return NewHTTPError(503, message)
}

// Type checking functions
func IsValidationError(err error) bool {
	_, ok := err.(*ValidationError)
	return ok
}

func IsBusinessError(err error) bool {
	_, ok := err.(*BusinessError)
	return ok
}

func IsHTTPError(err error) bool {
	_, ok := err.(*HTTPError)
	return ok
}

// GetHTTPStatusCode returns the HTTP status code for an error
func GetHTTPStatusCode(err error) int {
	if httpErr, ok := err.(*HTTPError); ok {
		return httpErr.Code
	}
	if IsValidationError(err) || IsBusinessError(err) {
		return 400
	}
	return 500
}
