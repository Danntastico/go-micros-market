package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/misterfancybg/go-micros-market/services/user-service/pkg/jwt"
	"github.com/misterfancybg/go-micros-market/services/user-service/pkg/response"
	apperrors "github.com/misterfancybg/go-micros-market/shared/pkg/errors"
)

// Context keys for user information
// Learning: Type-safe context keys prevent collisions
type ContextKey string

const (
	UserIDKey ContextKey = "user_id"
	EmailKey  ContextKey = "email"
	RoleKey   ContextKey = "role"
)

// AuthMiddleware handles authentication
type AuthMiddleware struct {
	jwtManager *jwt.JWTManager
}

// NewAuthMiddleware creates a new authentication middleware
func NewAuthMiddleware(jwtManager *jwt.JWTManager) *AuthMiddleware {
	return &AuthMiddleware{
		jwtManager: jwtManager,
	}
}

// RequireAuth is middleware that requires valid JWT authentication
// Learning: Middleware pattern in Go - function that returns http.Handler
//
// Example usage:
//
//	protectedHandler := authMiddleware.RequireAuth(userHandler.GetProfile)
//	mux.HandleFunc("GET /api/v1/users/profile", protectedHandler)
func (m *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Learning: Extract Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			response.Unauthorized(w, "Authorization header required")
			return
		}
		
		// Learning: Extract token from "Bearer <token>" format
		token, err := jwt.ExtractTokenFromHeader(authHeader)
		if err != nil {
			response.Unauthorized(w, "Invalid authorization header format")
			return
		}
		
		// Learning: Validate JWT token
		claims, err := m.jwtManager.ValidateToken(token)
		if err != nil {
			response.Unauthorized(w, "Invalid or expired token")
			return
		}
		
		// Learning: Add user information to request context
		// Next handlers can access this information
		ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
		ctx = context.WithValue(ctx, EmailKey, claims.Email)
		ctx = context.WithValue(ctx, RoleKey, claims.Role)
		
		// Learning: Create new request with updated context
		r = r.WithContext(ctx)
		
		// Learning: Call next handler in the chain
		next.ServeHTTP(w, r)
	})
}

// RequireRole is middleware that requires specific role
// Learning: Chainable middleware - combine authentication with authorization
//
// Example usage:
//
//	adminHandler := authMiddleware.RequireRole("admin")(adminHandler.ListUsers)
//	mux.HandleFunc("GET /api/v1/admin/users", adminHandler)
func (m *AuthMiddleware) RequireRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return m.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Learning: Get role from context (set by RequireAuth)
			userRole, ok := r.Context().Value(RoleKey).(string)
			if !ok {
				response.Unauthorized(w, "User role not found")
				return
			}
			
			// Learning: Check if user has required role
			if userRole != role {
				response.Forbidden(w, "Insufficient permissions")
				return
			}
			
			next.ServeHTTP(w, r)
		}))
	}
}

// OptionalAuth is middleware that extracts user info if token present, but doesn't require it
// Learning: Useful for endpoints that behave differently for authenticated vs anonymous users
func (m *AuthMiddleware) OptionalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		
		// If no auth header, proceed without user context
		if authHeader == "" {
			next.ServeHTTP(w, r)
			return
		}
		
		// Try to extract and validate token
		token, err := jwt.ExtractTokenFromHeader(authHeader)
		if err == nil {
			claims, err := m.jwtManager.ValidateToken(token)
			if err == nil {
				// Add user info to context if valid
				ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
				ctx = context.WithValue(ctx, EmailKey, claims.Email)
				ctx = context.WithValue(ctx, RoleKey, claims.Role)
				r = r.WithContext(ctx)
			}
		}
		
		// Proceed regardless of token validity
		next.ServeHTTP(w, r)
	})
}

// Helper functions to extract values from context

// GetUserID extracts user ID from context
func GetUserID(ctx context.Context) (uuid.UUID, error) {
	userID, ok := ctx.Value(UserIDKey).(uuid.UUID)
	if !ok {
		return uuid.Nil, apperrors.NewUnauthorizedError("user ID not found in context")
	}
	return userID, nil
}

// GetEmail extracts email from context
func GetEmail(ctx context.Context) (string, error) {
	email, ok := ctx.Value(EmailKey).(string)
	if !ok {
		return "", apperrors.NewUnauthorizedError("email not found in context")
	}
	return email, nil
}

// GetRole extracts role from context
func GetRole(ctx context.Context) (string, error) {
	role, ok := ctx.Value(RoleKey).(string)
	if !ok {
		return "", apperrors.NewUnauthorizedError("role not found in context")
	}
	return role, nil
}

