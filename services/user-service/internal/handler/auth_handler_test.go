package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/misterfancybg/go-micros-market/services/user-service/internal/domain"
	"github.com/misterfancybg/go-micros-market/services/user-service/pkg/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockUserService is a mock for UserService
type MockUserService struct {
	mock.Mock
}

func (m *MockUserService) Register(req *domain.RegisterRequest) (*domain.User, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserService) GetProfile(userID uuid.UUID) (*domain.User, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserService) UpdateProfile(userID uuid.UUID, req *domain.UpdateProfileRequest) (*domain.User, error) {
	args := m.Called(userID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserService) ListUsers(offset, limit int) ([]*domain.User, int64, error) {
	args := m.Called(offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*domain.User), args.Get(1).(int64), args.Error(2)
}

func (m *MockUserService) DeleteUser(userID uuid.UUID) error {
	args := m.Called(userID)
	return args.Error(0)
}

// MockAuthService is a mock for AuthService
type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) Login(req *domain.LoginRequest) (string, error) {
	args := m.Called(req)
	return args.String(0), args.Error(1)
}

func (m *MockAuthService) ValidateToken(token string) (*jwt.Claims, error) {
	args := m.Called(token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*jwt.Claims), args.Error(1)
}

func (m *MockAuthService) RefreshToken(oldToken string) (string, error) {
	args := m.Called(oldToken)
	return args.String(0), args.Error(1)
}

// TestAuthHandler_Register tests the registration handler
func TestAuthHandler_Register(t *testing.T) {
	t.Run("successful registration", func(t *testing.T) {
		mockUserService := new(MockUserService)
		mockAuthService := new(MockAuthService)
		handler := NewAuthHandler(mockUserService, mockAuthService)
		
		reqBody := domain.RegisterRequest{
			Email:     "test@example.com",
			Password:  "SecurePass123!",
			FirstName: "John",
			LastName:  "Doe",
		}
		
		expectedUser := &domain.User{
			ID:        uuid.New(),
			Email:     reqBody.Email,
			FirstName: reqBody.FirstName,
			LastName:  reqBody.LastName,
			Role:      "customer",
			CreatedAt: time.Now(),
		}
		
		mockUserService.On("Register", &reqBody).Return(expectedUser, nil)
		
		// Learning: Create HTTP request with JSON body
		jsonBody, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		
		// Learning: ResponseRecorder captures the response
		rr := httptest.NewRecorder()
		
		// Call handler
		handler.Register(rr, req)
		
		// Assertions
		assert.Equal(t, http.StatusCreated, rr.Code)
		
		var response map[string]interface{}
		err := json.NewDecoder(rr.Body).Decode(&response)
		assert.NoError(t, err)
		assert.True(t, response["success"].(bool))
		
		mockUserService.AssertExpectations(t)
	})
	
	t.Run("invalid JSON body", func(t *testing.T) {
		mockUserService := new(MockUserService)
		mockAuthService := new(MockAuthService)
		handler := NewAuthHandler(mockUserService, mockAuthService)
		
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString("invalid json"))
		req.Header.Set("Content-Type", "application/json")
		
		rr := httptest.NewRecorder()
		handler.Register(rr, req)
		
		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})
	
	t.Run("validation error", func(t *testing.T) {
		mockUserService := new(MockUserService)
		mockAuthService := new(MockAuthService)
		handler := NewAuthHandler(mockUserService, mockAuthService)
		
		reqBody := domain.RegisterRequest{
			Email:     "invalid-email",
			Password:  "weak",
			FirstName: "John",
			LastName:  "Doe",
		}
		
		jsonBody, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		
		rr := httptest.NewRecorder()
		handler.Register(rr, req)
		
		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})
}

// TestAuthHandler_Login tests the login handler
func TestAuthHandler_Login(t *testing.T) {
	t.Run("successful login", func(t *testing.T) {
		mockUserService := new(MockUserService)
		mockAuthService := new(MockAuthService)
		handler := NewAuthHandler(mockUserService, mockAuthService)
		
		reqBody := domain.LoginRequest{
			Email:    "test@example.com",
			Password: "Password123!",
		}
		
		expectedToken := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
		
		mockAuthService.On("Login", &reqBody).Return(expectedToken, nil)
		
		jsonBody, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		
		rr := httptest.NewRecorder()
		handler.Login(rr, req)
		
		assert.Equal(t, http.StatusOK, rr.Code)
		
		var response map[string]interface{}
		err := json.NewDecoder(rr.Body).Decode(&response)
		assert.NoError(t, err)
		assert.True(t, response["success"].(bool))
		
		data := response["data"].(map[string]interface{})
		assert.Equal(t, expectedToken, data["token"])
		
		mockAuthService.AssertExpectations(t)
	})
	
	t.Run("invalid credentials", func(t *testing.T) {
		mockUserService := new(MockUserService)
		mockAuthService := new(MockAuthService)
		handler := NewAuthHandler(mockUserService, mockAuthService)
		
		reqBody := domain.LoginRequest{
			Email:    "test@example.com",
			Password: "WrongPassword",
		}
		
		mockAuthService.On("Login", &reqBody).Return("", errors.New("invalid credentials"))
		
		jsonBody, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		
		rr := httptest.NewRecorder()
		handler.Login(rr, req)
		
		assert.Equal(t, http.StatusUnauthorized, rr.Code)
		
		mockAuthService.AssertExpectations(t)
	})
}

