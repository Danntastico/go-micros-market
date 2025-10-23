package errors

import (
	"errors"
	"fmt"
	"net/http"
)

// AppError represents an application-specific error with HTTP status code
// Learning: Custom error types allow you to attach additional context
type AppError struct {
	Code       string `json:"code"`        // Machine-readable error code
	Message    string `json:"message"`     // Human-readable message
	StatusCode int    `json:"-"`           // HTTP status code (not sent in JSON)
	Err        error  `json:"-"`           // Underlying error (not sent in JSON)
}

// Error implements the error interface
// Learning: Any type with Error() string method can be used as an error
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Unwrap returns the underlying error
// Learning: Unwrap allows errors.Is() and errors.As() to work with wrapped errors
func (e *AppError) Unwrap() error {
	return e.Err
}

// Common error codes
const (
	ErrCodeNotFound      = "NOT_FOUND"
	ErrCodeUnauthorized  = "UNAUTHORIZED"
	ErrCodeForbidden     = "FORBIDDEN"
	ErrCodeValidation    = "VALIDATION_ERROR"
	ErrCodeConflict      = "CONFLICT"
	ErrCodeInternal      = "INTERNAL_ERROR"
	ErrCodeBadRequest    = "BAD_REQUEST"
	ErrCodeUnprocessable = "UNPROCESSABLE_ENTITY"
)

// Sentinel errors for common cases
// Learning: Sentinel errors are predefined error values you can check with errors.Is()
var (
	// ErrNotFound represents a resource not found error
	ErrNotFound = &AppError{
		Code:       ErrCodeNotFound,
		Message:    "Resource not found",
		StatusCode: http.StatusNotFound,
	}
	
	// ErrUnauthorized represents an authentication error
	ErrUnauthorized = &AppError{
		Code:       ErrCodeUnauthorized,
		Message:    "Authentication required",
		StatusCode: http.StatusUnauthorized,
	}
	
	// ErrForbidden represents an authorization error
	ErrForbidden = &AppError{
		Code:       ErrCodeForbidden,
		Message:    "Access forbidden",
		StatusCode: http.StatusForbidden,
	}
	
	// ErrValidation represents a validation error
	ErrValidation = &AppError{
		Code:       ErrCodeValidation,
		Message:    "Validation failed",
		StatusCode: http.StatusBadRequest,
	}
	
	// ErrConflict represents a conflict error (e.g., duplicate email)
	ErrConflict = &AppError{
		Code:       ErrCodeConflict,
		Message:    "Resource conflict",
		StatusCode: http.StatusConflict,
	}
	
	// ErrInternal represents an internal server error
	ErrInternal = &AppError{
		Code:       ErrCodeInternal,
		Message:    "Internal server error",
		StatusCode: http.StatusInternalServerError,
	}
)

// NewNotFoundError creates a new not found error with custom message
// Learning: Factory functions create errors with specific types
func NewNotFoundError(resource string) *AppError {
	return &AppError{
		Code:       ErrCodeNotFound,
		Message:    fmt.Sprintf("%s not found", resource),
		StatusCode: http.StatusNotFound,
	}
}

// NewUnauthorizedError creates a new unauthorized error
func NewUnauthorizedError(message string) *AppError {
	if message == "" {
		message = "Authentication required"
	}
	return &AppError{
		Code:       ErrCodeUnauthorized,
		Message:    message,
		StatusCode: http.StatusUnauthorized,
	}
}

// NewValidationError creates a new validation error
func NewValidationError(message string) *AppError {
	return &AppError{
		Code:       ErrCodeValidation,
		Message:    message,
		StatusCode: http.StatusBadRequest,
	}
}

// NewConflictError creates a new conflict error
func NewConflictError(message string) *AppError {
	return &AppError{
		Code:       ErrCodeConflict,
		Message:    message,
		StatusCode: http.StatusConflict,
	}
}

// NewInternalError creates a new internal error
// Learning: Wrap the underlying error to preserve stack trace
func NewInternalError(err error) *AppError {
	return &AppError{
		Code:       ErrCodeInternal,
		Message:    "An internal error occurred",
		StatusCode: http.StatusInternalServerError,
		Err:        err,
	}
}

// NewBadRequestError creates a new bad request error
func NewBadRequestError(message string) *AppError {
	return &AppError{
		Code:       ErrCodeBadRequest,
		Message:    message,
		StatusCode: http.StatusBadRequest,
	}
}

// WrapError wraps an existing error with additional context
// Learning: Error wrapping preserves the original error while adding context
func WrapError(err error, message string) *AppError {
	if err == nil {
		return nil
	}
	
	// Learning: If it's already an AppError, preserve the status code
	var appErr *AppError
	if errors.As(err, &appErr) {
		return &AppError{
			Code:       appErr.Code,
			Message:    message,
			StatusCode: appErr.StatusCode,
			Err:        err,
		}
	}
	
	// Otherwise, treat as internal error
	return &AppError{
		Code:       ErrCodeInternal,
		Message:    message,
		StatusCode: http.StatusInternalServerError,
		Err:        err,
	}
}

// IsNotFound checks if an error is a not found error
// Learning: Helper functions make error checking easier
func IsNotFound(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.StatusCode == http.StatusNotFound
	}
	return false
}

// IsUnauthorized checks if an error is an unauthorized error
func IsUnauthorized(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.StatusCode == http.StatusUnauthorized
	}
	return false
}

// IsValidation checks if an error is a validation error
func IsValidation(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == ErrCodeValidation
	}
	return false
}

// IsConflict checks if an error is a conflict error
func IsConflict(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.StatusCode == http.StatusConflict
	}
	return false
}

// GetStatusCode extracts HTTP status code from error
// Learning: Centralized status code extraction
func GetStatusCode(err error) int {
	if err == nil {
		return http.StatusOK
	}
	
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.StatusCode
	}
	
	// Default to internal server error for unknown errors
	return http.StatusInternalServerError
}

// ErrorResponse represents the JSON structure for error responses
// Learning: Separate response structure from error type
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail contains error information for API responses
type ErrorDetail struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// ToErrorResponse converts an error to ErrorResponse
// Learning: Conversion functions keep concerns separated
func ToErrorResponse(err error, details interface{}) ErrorResponse {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return ErrorResponse{
			Error: ErrorDetail{
				Code:    appErr.Code,
				Message: appErr.Message,
				Details: details,
			},
		}
	}
	
	// Unknown error - don't expose internal details
	return ErrorResponse{
		Error: ErrorDetail{
			Code:    ErrCodeInternal,
			Message: "An unexpected error occurred",
			Details: details,
		},
	}
}

