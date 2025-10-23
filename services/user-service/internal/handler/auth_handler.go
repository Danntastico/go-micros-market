package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/misterfancybg/go-micros-market/services/user-service/internal/domain"
	"github.com/misterfancybg/go-micros-market/services/user-service/internal/service"
	"github.com/misterfancybg/go-micros-market/services/user-service/pkg/response"
	apperrors "github.com/misterfancybg/go-micros-market/shared/pkg/errors"
)

// AuthHandler handles authentication-related HTTP requests
// Learning: Handlers are the HTTP layer - they don't contain business logic
type AuthHandler struct {
	userService service.UserService
	authService service.AuthService
	validate    *validator.Validate
}

// NewAuthHandler creates a new authentication handler
// Learning: Constructor pattern for dependency injection
func NewAuthHandler(userService service.UserService, authService service.AuthService) *AuthHandler {
	return &AuthHandler{
		userService: userService,
		authService: authService,
		validate:    validator.New(),
	}
}

// Register handles user registration
// Learning: Handler responsibilities:
// 1. Parse request body
// 2. Validate input
// 3. Call service layer
// 4. Format response
//
// HTTP Method: POST
// Path: /api/v1/auth/register
// Request Body: RegisterRequest JSON
// Response: 201 Created with user data
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	// Learning: Parse JSON request body
	var req domain.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	defer r.Body.Close()
	
	// Learning: Validate request using struct tags
	if err := h.validate.Struct(req); err != nil {
		// Learning: Extract validation errors
		validationErrors := make(map[string]string)
		for _, err := range err.(validator.ValidationErrors) {
			field := err.Field()
			switch err.Tag() {
			case "required":
				validationErrors[field] = field + " is required"
			case "email":
				validationErrors[field] = "Invalid email format"
			case "min":
				validationErrors[field] = field + " is too short"
			default:
				validationErrors[field] = "Invalid " + field
			}
		}
		
		details := response.FormatValidationErrors(validationErrors)
		response.ErrorWithDetails(w, apperrors.ErrValidation, details)
		return
	}
	
	// Learning: Call service layer for business logic
	user, err := h.userService.Register(&req)
	if err != nil {
		response.Error(w, err)
		return
	}
	
	// Learning: Return sanitized user data (no password)
	response.Created(w, user.ToResponse())
}

// Login handles user authentication
// Learning: Returns JWT token on successful authentication
//
// HTTP Method: POST
// Path: /api/v1/auth/login
// Request Body: LoginRequest JSON
// Response: 200 OK with JWT token
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req domain.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	defer r.Body.Close()
	
	// Validate request
	if err := h.validate.Struct(req); err != nil {
		response.BadRequest(w, "Invalid email or password format")
		return
	}
	
	// Learning: Call auth service to verify credentials and get token
	token, err := h.authService.Login(&req)
	if err != nil {
		response.Error(w, err)
		return
	}
	
	// Learning: Return token in response
	// Client should store this token and send it in Authorization header
	tokenResponse := map[string]interface{}{
		"token": token,
		"type":  "Bearer",
	}
	
	response.Success(w, http.StatusOK, tokenResponse)
}

// RefreshToken handles token refresh
// Learning: Allows extending session without re-authentication
//
// HTTP Method: POST
// Path: /api/v1/auth/refresh
// Headers: Authorization: Bearer <old_token>
// Response: 200 OK with new JWT token
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	// Learning: Extract token from Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		response.Unauthorized(w, "Authorization header required")
		return
	}
	
	// Extract token (remove "Bearer " prefix)
	var token string
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		token = authHeader[7:]
	} else {
		response.Unauthorized(w, "Invalid authorization header format")
		return
	}
	
	// Refresh token
	newToken, err := h.authService.RefreshToken(token)
	if err != nil {
		response.Error(w, err)
		return
	}
	
	tokenResponse := map[string]interface{}{
		"token": newToken,
		"type":  "Bearer",
	}
	
	response.Success(w, http.StatusOK, tokenResponse)
}

// Logout handles user logout
// Learning: With stateless JWT, logout is typically client-side
// In production, you might add token to a blacklist in Redis
//
// HTTP Method: POST
// Path: /api/v1/auth/logout
// Headers: Authorization: Bearer <token>
// Response: 204 No Content
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// Learning: For stateless JWT, the client should:
	// 1. Remove token from storage
	// 2. Stop sending it in requests
	
	// In production, you might:
	// - Add token to Redis blacklist
	// - Track token revocation
	// - Use short-lived access tokens + long-lived refresh tokens
	
	response.NoContent(w)
}

