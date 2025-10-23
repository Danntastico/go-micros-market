package service

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/misterfancybg/go-micros-market/services/user-service/internal/domain"
	"github.com/misterfancybg/go-micros-market/services/user-service/pkg/password"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNewAuthService tests auth service creation
func TestNewAuthService(t *testing.T) {
	mockRepo := new(MockUserRepository)
	jwtSecret := "test-secret"
	tokenExpiration := 24 * time.Hour
	
	service := NewAuthService(mockRepo, jwtSecret, tokenExpiration)
	
	assert.NotNil(t, service)
}

// TestAuthService_Login tests user login
func TestAuthService_Login(t *testing.T) {
	jwtSecret := "test-secret-key"
	tokenExpiration := 24 * time.Hour
	
	t.Run("login with valid credentials", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := NewAuthService(mockRepo, jwtSecret, tokenExpiration)
		
		plainPassword := "SecurePassword123!"
		hashedPassword, err := password.HashPassword(plainPassword)
		require.NoError(t, err)
		
		user := &domain.User{
			ID:        uuid.New(),
			Email:     "test@example.com",
			Password:  hashedPassword,
			FirstName: "Test",
			LastName:  "User",
			Role:      "customer",
			IsActive:  true,
		}
		
		req := &domain.LoginRequest{
			Email:    "test@example.com",
			Password: plainPassword,
		}
		
		mockRepo.On("FindByEmail", req.Email).Return(user, nil)
		
		token, err := service.Login(req)
		
		assert.NoError(t, err)
		assert.NotEmpty(t, token)
		
		mockRepo.AssertExpectations(t)
	})
	
	t.Run("login with incorrect password", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := NewAuthService(mockRepo, jwtSecret, tokenExpiration)
		
		hashedPassword, err := password.HashPassword("CorrectPassword123!")
		require.NoError(t, err)
		
		user := &domain.User{
			ID:       uuid.New(),
			Email:    "test@example.com",
			Password: hashedPassword,
			IsActive: true,
		}
		
		req := &domain.LoginRequest{
			Email:    "test@example.com",
			Password: "WrongPassword123!",
		}
		
		mockRepo.On("FindByEmail", req.Email).Return(user, nil)
		
		token, err := service.Login(req)
		
		assert.Error(t, err)
		assert.Empty(t, token)
		assert.Contains(t, err.Error(), "invalid credentials")
		
		mockRepo.AssertExpectations(t)
	})
	
	t.Run("login with non-existent user", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := NewAuthService(mockRepo, jwtSecret, tokenExpiration)
		
		req := &domain.LoginRequest{
			Email:    "nonexistent@example.com",
			Password: "Password123!",
		}
		
		mockRepo.On("FindByEmail", req.Email).Return(nil, nil)
		
		token, err := service.Login(req)
		
		assert.Error(t, err)
		assert.Empty(t, token)
		assert.Contains(t, err.Error(), "invalid credentials")
		
		mockRepo.AssertExpectations(t)
	})
	
	t.Run("login with inactive user", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := NewAuthService(mockRepo, jwtSecret, tokenExpiration)
		
		hashedPassword, err := password.HashPassword("Password123!")
		require.NoError(t, err)
		
		user := &domain.User{
			ID:       uuid.New(),
			Email:    "inactive@example.com",
			Password: hashedPassword,
			IsActive: false, // User is inactive
		}
		
		req := &domain.LoginRequest{
			Email:    "inactive@example.com",
			Password: "Password123!",
		}
		
		mockRepo.On("FindByEmail", req.Email).Return(user, nil)
		
		token, err := service.Login(req)
		
		assert.Error(t, err)
		assert.Empty(t, token)
		assert.Contains(t, err.Error(), "inactive")
		
		mockRepo.AssertExpectations(t)
	})
	
	t.Run("login with nil request", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := NewAuthService(mockRepo, jwtSecret, tokenExpiration)
		
		token, err := service.Login(nil)
		
		assert.Error(t, err)
		assert.Empty(t, token)
	})
	
	t.Run("login with invalid email", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := NewAuthService(mockRepo, jwtSecret, tokenExpiration)
		
		req := &domain.LoginRequest{
			Email:    "invalid-email",
			Password: "Password123!",
		}
		
		token, err := service.Login(req)
		
		assert.Error(t, err)
		assert.Empty(t, token)
	})
}

// TestAuthService_ValidateToken tests token validation
func TestAuthService_ValidateToken(t *testing.T) {
	jwtSecret := "test-secret-key"
	tokenExpiration := 24 * time.Hour
	mockRepo := new(MockUserRepository)
	service := NewAuthService(mockRepo, jwtSecret, tokenExpiration)
	
	t.Run("validate valid token", func(t *testing.T) {
		// Generate a valid token first
		plainPassword := "Password123!"
		hashedPassword, err := password.HashPassword(plainPassword)
		require.NoError(t, err)
		
		user := &domain.User{
			ID:       uuid.New(),
			Email:    "test@example.com",
			Password: hashedPassword,
			Role:     "customer",
			IsActive: true,
		}
		
		loginReq := &domain.LoginRequest{
			Email:    user.Email,
			Password: plainPassword,
		}
		
		mockRepo.On("FindByEmail", loginReq.Email).Return(user, nil)
		
		token, err := service.Login(loginReq)
		require.NoError(t, err)
		
		// Now validate the token
		claims, err := service.ValidateToken(token)
		
		assert.NoError(t, err)
		assert.NotNil(t, claims)
		assert.Equal(t, user.ID, claims.UserID)
		assert.Equal(t, user.Email, claims.Email)
		assert.Equal(t, user.Role, claims.Role)
	})
	
	t.Run("validate invalid token", func(t *testing.T) {
		claims, err := service.ValidateToken("invalid.token.here")
		
		assert.Error(t, err)
		assert.Nil(t, claims)
	})
	
	t.Run("validate empty token", func(t *testing.T) {
		claims, err := service.ValidateToken("")
		
		assert.Error(t, err)
		assert.Nil(t, claims)
	})
}

// TestAuthService_RefreshToken tests token refresh
func TestAuthService_RefreshToken(t *testing.T) {
	jwtSecret := "test-secret-key"
	tokenExpiration := 24 * time.Hour
	mockRepo := new(MockUserRepository)
	service := NewAuthService(mockRepo, jwtSecret, tokenExpiration)
	
	t.Run("refresh valid token", func(t *testing.T) {
		// Generate a valid token first
		plainPassword := "Password123!"
		hashedPassword, err := password.HashPassword(plainPassword)
		require.NoError(t, err)
		
		user := &domain.User{
			ID:       uuid.New(),
			Email:    "test@example.com",
			Password: hashedPassword,
			Role:     "customer",
			IsActive: true,
		}
		
		loginReq := &domain.LoginRequest{
			Email:    user.Email,
			Password: plainPassword,
		}
		
		mockRepo.On("FindByEmail", loginReq.Email).Return(user, nil)
		
		oldToken, err := service.Login(loginReq)
		require.NoError(t, err)
		
		// Small delay to ensure different timestamps
		time.Sleep(time.Millisecond)
		
		// Refresh the token
		newToken, err := service.RefreshToken(oldToken)
		
		assert.NoError(t, err)
		assert.NotEmpty(t, newToken)
		assert.NotEqual(t, oldToken, newToken, "New token should be different from old token")
		
		// Validate new token
		claims, err := service.ValidateToken(newToken)
		assert.NoError(t, err)
		assert.Equal(t, user.ID, claims.UserID)
	})
	
	t.Run("refresh invalid token", func(t *testing.T) {
		newToken, err := service.RefreshToken("invalid.token.here")
		
		assert.Error(t, err)
		assert.Empty(t, newToken)
	})
}

