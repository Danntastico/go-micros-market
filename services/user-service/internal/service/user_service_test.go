package service

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/misterfancybg/go-micros-market/services/user-service/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockUserRepository is a mock implementation of UserRepository for testing
// Learning: Mocks let us test service layer without a real database
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(user *domain.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) FindByEmail(email string) (*domain.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) FindByID(id uuid.UUID) (*domain.User, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) Update(user *domain.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(id uuid.UUID) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockUserRepository) List(offset, limit int) ([]*domain.User, error) {
	args := m.Called(offset, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.User), args.Error(1)
}

func (m *MockUserRepository) Count() (int64, error) {
	args := m.Called()
	return args.Get(0).(int64), args.Error(1)
}

// TestNewUserService tests service creation
func TestNewUserService(t *testing.T) {
	mockRepo := new(MockUserRepository)
	
	service := NewUserService(mockRepo)
	
	assert.NotNil(t, service)
}

// TestUserService_Register tests user registration
func TestUserService_Register(t *testing.T) {
	t.Run("register user successfully", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := NewUserService(mockRepo)
		
		req := &domain.RegisterRequest{
			Email:     "newuser@example.com",
			Password:  "SecurePass123!",
			FirstName: "John",
			LastName:  "Doe",
		}
		
		// Learning: Set up mock expectations
		mockRepo.On("FindByEmail", req.Email).Return(nil, nil) // Email doesn't exist
		mockRepo.On("Create", mock.AnythingOfType("*domain.User")).Return(nil)
		
		user, err := service.Register(req)
		
		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, req.Email, user.Email)
		assert.Equal(t, req.FirstName, user.FirstName)
		// Password should be hashed
		assert.NotEqual(t, req.Password, user.Password)
		assert.NotEmpty(t, user.Password)
		
		// Learning: Verify mock was called as expected
		mockRepo.AssertExpectations(t)
	})
	
	t.Run("register with existing email fails", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := NewUserService(mockRepo)
		
		req := &domain.RegisterRequest{
			Email:     "existing@example.com",
			Password:  "SecurePass123!",
			FirstName: "Jane",
			LastName:  "Smith",
		}
		
		existingUser := &domain.User{
			ID:    uuid.New(),
			Email: req.Email,
		}
		
		// Mock returns existing user
		mockRepo.On("FindByEmail", req.Email).Return(existingUser, nil)
		
		user, err := service.Register(req)
		
		assert.Error(t, err)
		assert.Nil(t, user)
		assert.Contains(t, err.Error(), "already exists")
		
		mockRepo.AssertExpectations(t)
	})
	
	t.Run("register with invalid email", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := NewUserService(mockRepo)
		
		req := &domain.RegisterRequest{
			Email:     "invalid-email",
			Password:  "SecurePass123!",
			FirstName: "John",
			LastName:  "Doe",
		}
		
		user, err := service.Register(req)
		
		assert.Error(t, err)
		assert.Nil(t, user)
		
		// No repository calls should be made
		mockRepo.AssertNotCalled(t, "FindByEmail")
		mockRepo.AssertNotCalled(t, "Create")
	})
	
	t.Run("register with weak password", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := NewUserService(mockRepo)
		
		req := &domain.RegisterRequest{
			Email:     "user@example.com",
			Password:  "weak",
			FirstName: "John",
			LastName:  "Doe",
		}
		
		user, err := service.Register(req)
		
		assert.Error(t, err)
		assert.Nil(t, user)
	})
	
	t.Run("register with nil request", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := NewUserService(mockRepo)
		
		user, err := service.Register(nil)
		
		assert.Error(t, err)
		assert.Nil(t, user)
	})
}

// TestUserService_GetProfile tests retrieving user profile
func TestUserService_GetProfile(t *testing.T) {
	t.Run("get existing user profile", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := NewUserService(mockRepo)
		
		userID := uuid.New()
		expectedUser := &domain.User{
			ID:        userID,
			Email:     "test@example.com",
			FirstName: "Test",
			LastName:  "User",
			Role:      "customer",
		}
		
		mockRepo.On("FindByID", userID).Return(expectedUser, nil)
		
		user, err := service.GetProfile(userID)
		
		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, expectedUser.ID, user.ID)
		assert.Equal(t, expectedUser.Email, user.Email)
		
		mockRepo.AssertExpectations(t)
	})
	
	t.Run("get non-existent user", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := NewUserService(mockRepo)
		
		userID := uuid.New()
		
		mockRepo.On("FindByID", userID).Return(nil, nil)
		
		user, err := service.GetProfile(userID)
		
		assert.Error(t, err)
		assert.Nil(t, user)
		assert.Contains(t, err.Error(), "not found")
		
		mockRepo.AssertExpectations(t)
	})
	
	t.Run("repository error", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := NewUserService(mockRepo)
		
		userID := uuid.New()
		dbError := errors.New("database error")
		
		mockRepo.On("FindByID", userID).Return(nil, dbError)
		
		user, err := service.GetProfile(userID)
		
		assert.Error(t, err)
		assert.Nil(t, user)
		
		mockRepo.AssertExpectations(t)
	})
}

// TestUserService_UpdateProfile tests updating user profile
func TestUserService_UpdateProfile(t *testing.T) {
	t.Run("update profile successfully", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := NewUserService(mockRepo)
		
		userID := uuid.New()
		existingUser := &domain.User{
			ID:        userID,
			Email:     "test@example.com",
			FirstName: "Old",
			LastName:  "Name",
			Role:      "customer",
		}
		
		updateReq := &domain.UpdateProfileRequest{
			FirstName: "New",
			LastName:  "Name",
			Phone:     "1234567890",
		}
		
		mockRepo.On("FindByID", userID).Return(existingUser, nil)
		mockRepo.On("Update", mock.AnythingOfType("*domain.User")).Return(nil)
		
		user, err := service.UpdateProfile(userID, updateReq)
		
		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, "New", user.FirstName)
		assert.Equal(t, "Name", user.LastName)
		assert.Equal(t, "1234567890", user.Phone)
		
		mockRepo.AssertExpectations(t)
	})
	
	t.Run("update non-existent user", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := NewUserService(mockRepo)
		
		userID := uuid.New()
		updateReq := &domain.UpdateProfileRequest{
			FirstName: "New",
		}
		
		mockRepo.On("FindByID", userID).Return(nil, nil)
		
		user, err := service.UpdateProfile(userID, updateReq)
		
		assert.Error(t, err)
		assert.Nil(t, user)
		
		mockRepo.AssertExpectations(t)
	})
	
	t.Run("update with nil request", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := NewUserService(mockRepo)
		
		user, err := service.UpdateProfile(uuid.New(), nil)
		
		assert.Error(t, err)
		assert.Nil(t, user)
	})
}

// TestUserService_ListUsers tests listing users with pagination
func TestUserService_ListUsers(t *testing.T) {
	t.Run("list users successfully", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := NewUserService(mockRepo)
		
		expectedUsers := []*domain.User{
			{ID: uuid.New(), Email: "user1@example.com"},
			{ID: uuid.New(), Email: "user2@example.com"},
		}
		
		mockRepo.On("List", 0, 10).Return(expectedUsers, nil)
		mockRepo.On("Count").Return(int64(2), nil)
		
		users, total, err := service.ListUsers(0, 10)
		
		assert.NoError(t, err)
		assert.Len(t, users, 2)
		assert.Equal(t, int64(2), total)
		
		mockRepo.AssertExpectations(t)
	})
	
	t.Run("list with invalid pagination", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := NewUserService(mockRepo)
		
		users, total, err := service.ListUsers(-1, 0)
		
		assert.Error(t, err)
		assert.Nil(t, users)
		assert.Equal(t, int64(0), total)
	})
}

