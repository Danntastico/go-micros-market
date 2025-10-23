package response

import (
	"encoding/json"
	"net/http"

	apperrors "github.com/misterfancybg/go-micros-market/shared/pkg/errors"
)

// SuccessResponse represents a successful API response
// Learning: Consistent response structure makes APIs easier to consume
type SuccessResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
}

// ErrorResponse represents an error API response
type ErrorResponse struct {
	Success bool                      `json:"success"`
	Error   apperrors.ErrorDetail     `json:"error"`
}

// PaginationMeta contains pagination information
// Learning: Include pagination metadata to help clients navigate results
type PaginationMeta struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// Success sends a successful JSON response
// Learning: Centralized response function ensures consistency
//
// Example usage:
//
//	response.Success(w, http.StatusOK, user)
func Success(w http.ResponseWriter, statusCode int, data interface{}) {
	// Learning: Always set Content-Type header
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	resp := SuccessResponse{
		Success: true,
		Data:    data,
	}
	
	// Learning: Encode directly to writer for efficiency
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		// Learning: If encoding fails, we can't send a proper response
		// Log the error (in production)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// SuccessWithMeta sends a successful response with metadata
// Learning: Use this for paginated responses
//
// Example usage:
//
//	meta := response.NewPaginationMeta(1, 20, total)
//	response.SuccessWithMeta(w, http.StatusOK, users, meta)
func SuccessWithMeta(w http.ResponseWriter, statusCode int, data interface{}, meta interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	resp := SuccessResponse{
		Success: true,
		Data:    data,
		Meta:    meta,
	}
	
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// Error sends an error JSON response
// Learning: Use custom AppError types for rich error information
//
// Example usage:
//
//	response.Error(w, apperrors.NewNotFoundError("user"))
func Error(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	
	// Learning: Extract status code from error
	statusCode := apperrors.GetStatusCode(err)
	w.WriteHeader(statusCode)
	
	// Learning: Convert error to response format
	errorResp := apperrors.ToErrorResponse(err, nil)
	
	resp := ErrorResponse{
		Success: false,
		Error:   errorResp.Error,
	}
	
	if encodeErr := json.NewEncoder(w).Encode(resp); encodeErr != nil {
		// Last resort - plain text error
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// ErrorWithDetails sends an error with additional details
// Learning: Details can include validation errors, field-specific messages, etc.
//
// Example usage:
//
//	details := map[string]string{"email": "invalid format"}
//	response.ErrorWithDetails(w, apperrors.ErrValidation, details)
func ErrorWithDetails(w http.ResponseWriter, err error, details interface{}) {
	w.Header().Set("Content-Type", "application/json")
	
	statusCode := apperrors.GetStatusCode(err)
	w.WriteHeader(statusCode)
	
	errorResp := apperrors.ToErrorResponse(err, details)
	
	resp := ErrorResponse{
		Success: false,
		Error:   errorResp.Error,
	}
	
	if encodeErr := json.NewEncoder(w).Encode(resp); encodeErr != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// Created sends a 201 Created response
// Learning: Convenience method for resource creation
func Created(w http.ResponseWriter, data interface{}) {
	Success(w, http.StatusCreated, data)
}

// NoContent sends a 204 No Content response
// Learning: Use for successful operations that return no data (like DELETE)
func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

// BadRequest sends a 400 Bad Request response
func BadRequest(w http.ResponseWriter, message string) {
	Error(w, apperrors.NewBadRequestError(message))
}

// Unauthorized sends a 401 Unauthorized response
func Unauthorized(w http.ResponseWriter, message string) {
	if message == "" {
		message = "Authentication required"
	}
	Error(w, apperrors.NewUnauthorizedError(message))
}

// Forbidden sends a 403 Forbidden response
func Forbidden(w http.ResponseWriter, message string) {
	if message == "" {
		message = "Access forbidden"
	}
	err := &apperrors.AppError{
		Code:       apperrors.ErrCodeForbidden,
		Message:    message,
		StatusCode: http.StatusForbidden,
	}
	Error(w, err)
}

// NotFound sends a 404 Not Found response
func NotFound(w http.ResponseWriter, resource string) {
	Error(w, apperrors.NewNotFoundError(resource))
}

// Conflict sends a 409 Conflict response
func Conflict(w http.ResponseWriter, message string) {
	Error(w, apperrors.NewConflictError(message))
}

// InternalError sends a 500 Internal Server Error response
func InternalError(w http.ResponseWriter) {
	Error(w, apperrors.ErrInternal)
}

// NewPaginationMeta creates pagination metadata
// Learning: Helper function to calculate pagination values
//
// Example usage:
//
//	meta := response.NewPaginationMeta(1, 20, 100)
//	// Returns: {Page: 1, PerPage: 20, Total: 100, TotalPages: 5}
func NewPaginationMeta(page, perPage int, total int64) *PaginationMeta {
	totalPages := int(total) / perPage
	if int(total)%perPage > 0 {
		totalPages++
	}
	
	return &PaginationMeta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	}
}

// ValidationErrorDetails formats validation errors for API response
// Learning: Convert validator errors to user-friendly format
type ValidationErrorDetails struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// FormatValidationErrors converts validation errors to structured format
func FormatValidationErrors(errors map[string]string) []ValidationErrorDetails {
	details := make([]ValidationErrorDetails, 0, len(errors))
	
	for field, message := range errors {
		details = append(details, ValidationErrorDetails{
			Field:   field,
			Message: message,
		})
	}
	
	return details
}

