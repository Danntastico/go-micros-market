package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/misterfancybg/go-micros-market/services/user-service/pkg/jwt"
	"github.com/stretchr/testify/assert"
)

// TestNewAuthMiddleware tests middleware creation
func TestNewAuthMiddleware(t *testing.T) {
	jwtManager := jwt.NewJWTManager("secret", 24*time.Hour)
	middleware := NewAuthMiddleware(jwtManager)
	
	assert.NotNil(t, middleware)
}

// TestAuthMiddleware_RequireAuth tests authentication middleware
func TestAuthMiddleware_RequireAuth(t *testing.T) {
	jwtManager := jwt.NewJWTManager("test-secret", 24*time.Hour)
	middleware := NewAuthMiddleware(jwtManager)
	
	// Create a test handler that checks context
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Learning: Handler should have access to user ID from context
		userID := r.Context().Value(UserIDKey)
		assert.NotNil(t, userID)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Success"))
	})
	
	t.Run("valid token", func(t *testing.T) {
		// Generate valid token
		userID := uuid.New()
		token, err := jwtManager.GenerateToken(userID, "test@example.com", "customer")
		assert.NoError(t, err)
		
		// Create request with valid token
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		
		rr := httptest.NewRecorder()
		
		// Wrap handler with middleware
		handler := middleware.RequireAuth(testHandler)
		handler.ServeHTTP(rr, req)
		
		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "Success", rr.Body.String())
	})
	
	t.Run("missing authorization header", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		rr := httptest.NewRecorder()
		
		handler := middleware.RequireAuth(testHandler)
		handler.ServeHTTP(rr, req)
		
		assert.Equal(t, http.StatusUnauthorized, rr.Code)
	})
	
	t.Run("invalid token format", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Authorization", "InvalidFormat token")
		rr := httptest.NewRecorder()
		
		handler := middleware.RequireAuth(testHandler)
		handler.ServeHTTP(rr, req)
		
		assert.Equal(t, http.StatusUnauthorized, rr.Code)
	})
	
	t.Run("invalid token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Authorization", "Bearer invalid.token.here")
		rr := httptest.NewRecorder()
		
		handler := middleware.RequireAuth(testHandler)
		handler.ServeHTTP(rr, req)
		
		assert.Equal(t, http.StatusUnauthorized, rr.Code)
	})
	
	t.Run("expired token", func(t *testing.T) {
		// Create manager with very short expiration
		shortJwtManager := jwt.NewJWTManager("test-secret", 1*time.Millisecond)
		shortMiddleware := NewAuthMiddleware(shortJwtManager)
		
		userID := uuid.New()
		token, err := shortJwtManager.GenerateToken(userID, "test@example.com", "customer")
		assert.NoError(t, err)
		
		// Wait for token to expire
		time.Sleep(10 * time.Millisecond)
		
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rr := httptest.NewRecorder()
		
		handler := shortMiddleware.RequireAuth(testHandler)
		handler.ServeHTTP(rr, req)
		
		assert.Equal(t, http.StatusUnauthorized, rr.Code)
	})
}

// TestAuthMiddleware_RequireRole tests role-based authorization
func TestAuthMiddleware_RequireRole(t *testing.T) {
	jwtManager := jwt.NewJWTManager("test-secret", 24*time.Hour)
	middleware := NewAuthMiddleware(jwtManager)
	
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Success"))
	})
	
	t.Run("user has required role", func(t *testing.T) {
		// Generate token with admin role
		userID := uuid.New()
		token, err := jwtManager.GenerateToken(userID, "admin@example.com", "admin")
		assert.NoError(t, err)
		
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rr := httptest.NewRecorder()
		
		// Require admin role
		handler := middleware.RequireRole("admin")(testHandler)
		handler.ServeHTTP(rr, req)
		
		assert.Equal(t, http.StatusOK, rr.Code)
	})
	
	t.Run("user lacks required role", func(t *testing.T) {
		// Generate token with customer role
		userID := uuid.New()
		token, err := jwtManager.GenerateToken(userID, "user@example.com", "customer")
		assert.NoError(t, err)
		
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rr := httptest.NewRecorder()
		
		// Require admin role (but user is customer)
		handler := middleware.RequireRole("admin")(testHandler)
		handler.ServeHTTP(rr, req)
		
		assert.Equal(t, http.StatusForbidden, rr.Code)
	})
}

// TestAuthMiddleware_ContextPropagation tests context value propagation
func TestAuthMiddleware_ContextPropagation(t *testing.T) {
	jwtManager := jwt.NewJWTManager("test-secret", 24*time.Hour)
	middleware := NewAuthMiddleware(jwtManager)
	
	userID := uuid.New()
	email := "test@example.com"
	role := "customer"
	
	token, err := jwtManager.GenerateToken(userID, email, role)
	assert.NoError(t, err)
	
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Learning: Check all context values are propagated
		ctxUserID := r.Context().Value(UserIDKey)
		ctxEmail := r.Context().Value(EmailKey)
		ctxRole := r.Context().Value(RoleKey)
		
		assert.Equal(t, userID, ctxUserID)
		assert.Equal(t, email, ctxEmail)
		assert.Equal(t, role, ctxRole)
		
		w.WriteHeader(http.StatusOK)
	})
	
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	
	handler := middleware.RequireAuth(testHandler)
	handler.ServeHTTP(rr, req)
	
	assert.Equal(t, http.StatusOK, rr.Code)
}

