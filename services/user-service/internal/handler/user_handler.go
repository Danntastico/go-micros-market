package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/misterfancybg/go-micros-market/services/user-service/internal/domain"
	"github.com/misterfancybg/go-micros-market/services/user-service/internal/middleware"
	"github.com/misterfancybg/go-micros-market/services/user-service/internal/service"
	"github.com/misterfancybg/go-micros-market/services/user-service/pkg/response"
)

// UserHandler handles user-related HTTP requests
type UserHandler struct {
	userService service.UserService
	validate    *validator.Validate
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
		validate:    validator.New(),
	}
}

// GetProfile returns the authenticated user's profile
// Learning: User ID comes from middleware via context
//
// HTTP Method: GET
// Path: /api/v1/users/profile
// Headers: Authorization: Bearer <token>
// Response: 200 OK with user data
func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	// Learning: Extract user ID from context using helper function
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		response.Error(w, err)
		return
	}
	
	// Get user profile from service
	user, err := h.userService.GetProfile(userID)
	if err != nil {
		response.Error(w, err)
		return
	}
	
	response.Success(w, http.StatusOK, user.ToResponse())
}

// UpdateProfile updates the authenticated user's profile
// Learning: Partial updates - only provided fields are updated
//
// HTTP Method: PUT
// Path: /api/v1/users/profile
// Headers: Authorization: Bearer <token>
// Request Body: UpdateProfileRequest JSON
// Response: 200 OK with updated user data
func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	// Extract user ID from context using helper function
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		response.Error(w, err)
		return
	}
	
	// Parse request body
	var req domain.UpdateProfileRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	defer r.Body.Close()
	
	// Validate (only if fields are provided)
	if err := h.validate.Struct(req); err != nil {
		response.BadRequest(w, "Validation failed")
		return
	}
	
	// Update profile
	user, err := h.userService.UpdateProfile(userID, &req)
	if err != nil {
		response.Error(w, err)
		return
	}
	
	response.Success(w, http.StatusOK, user.ToResponse())
}

// ListUsers returns paginated list of users (admin only)
// Learning: Query parameters for pagination
//
// HTTP Method: GET
// Path: /api/v1/users?page=1&per_page=20
// Headers: Authorization: Bearer <token>
// Response: 200 OK with user list and pagination meta
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	// Learning: Parse query parameters
	pageStr := r.URL.Query().Get("page")
	perPageStr := r.URL.Query().Get("per_page")
	
	// Default values
	page := 1
	perPage := 20
	
	// Parse page number
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	
	// Parse per_page
	if perPageStr != "" {
		if pp, err := strconv.Atoi(perPageStr); err == nil && pp > 0 && pp <= 100 {
			perPage = pp
		}
	}
	
	// Learning: Calculate offset from page number
	offset := (page - 1) * perPage
	
	// Get users
	users, total, err := h.userService.ListUsers(offset, perPage)
	if err != nil {
		response.Error(w, err)
		return
	}
	
	// Convert to response format
	userResponses := make([]*domain.UserResponse, len(users))
	for i, user := range users {
		userResponses[i] = user.ToResponse()
	}
	
	// Learning: Include pagination metadata
	meta := response.NewPaginationMeta(page, perPage, total)
	
	response.SuccessWithMeta(w, http.StatusOK, userResponses, meta)
}

// DeleteUser soft deletes a user (admin only)
// Learning: Soft delete preserves data
//
// HTTP Method: DELETE
// Path: /api/v1/users/:id
// Headers: Authorization: Bearer <token>
// Response: 204 No Content
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	// Learning: Extract path parameter
	// With Go 1.22 ServeMux, we can use PathValue
	idStr := r.PathValue("id")
	if idStr == "" {
		response.BadRequest(w, "User ID is required")
		return
	}
	
	// Parse UUID
	userID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid user ID format")
		return
	}
	
	// Delete user
	if err := h.userService.DeleteUser(userID); err != nil {
		response.Error(w, err)
		return
	}
	
	response.NoContent(w)
}

// GetUserByID returns a specific user's profile (admin only)
// Learning: Admin can view any user's profile
//
// HTTP Method: GET
// Path: /api/v1/users/:id
// Headers: Authorization: Bearer <token>
// Response: 200 OK with user data
func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	// Extract path parameter
	idStr := r.PathValue("id")
	if idStr == "" {
		response.BadRequest(w, "User ID is required")
		return
	}
	
	// Parse UUID
	userID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid user ID format")
		return
	}
	
	// Get user
	user, err := h.userService.GetProfile(userID)
	if err != nil {
		response.Error(w, err)
		return
	}
	
	response.Success(w, http.StatusOK, user.ToResponse())
}

// GetUserIDFromContext is deprecated - use middleware.GetUserID instead
// Learning: Delegate to the middleware package for consistency
func GetUserIDFromContext(ctx context.Context) (uuid.UUID, error) {
	return middleware.GetUserID(ctx)
}

