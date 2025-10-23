package service

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/misterfancybg/go-micros-market/services/user-service/internal/domain"
	"github.com/misterfancybg/go-micros-market/services/user-service/internal/repository"
	"github.com/misterfancybg/go-micros-market/services/user-service/pkg/password"
	apperrors "github.com/misterfancybg/go-micros-market/shared/pkg/errors"
)

// UserService handles user-related business logic
// Learning: Services contain business logic and orchestrate repositories
type UserService interface {
	// Register creates a new user account
	Register(req *domain.RegisterRequest) (*domain.User, error)
	
	// GetProfile retrieves a user's profile
	GetProfile(userID uuid.UUID) (*domain.User, error)
	
	// UpdateProfile updates a user's profile
	UpdateProfile(userID uuid.UUID, req *domain.UpdateProfileRequest) (*domain.User, error)
	
	// ListUsers returns paginated list of users
	ListUsers(offset, limit int) ([]*domain.User, int64, error)
	
	// DeleteUser soft deletes a user
	DeleteUser(userID uuid.UUID) error
}

// userServiceImpl implements UserService
type userServiceImpl struct {
	userRepo repository.UserRepository
}

// NewUserService creates a new user service
// Learning: Dependency injection - service receives repository via constructor
func NewUserService(userRepo repository.UserRepository) UserService {
	return &userServiceImpl{
		userRepo: userRepo,
	}
}

// Register creates a new user account
// Learning: This method contains business logic:
// 1. Validate input
// 2. Check if user exists
// 3. Hash password
// 4. Create user
func (s *userServiceImpl) Register(req *domain.RegisterRequest) (*domain.User, error) {
	if req == nil {
		return nil, apperrors.NewValidationError("registration request cannot be nil")
	}
	
	// Validate password strength
	if err := password.IsValidPasswordStrength(req.Password); err != nil {
		return nil, apperrors.NewValidationError(err.Error())
	}
	
	// Learning: Check if user with email already exists (business rule)
	existingUser, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, apperrors.NewInternalError(err)
	}
	
	if existingUser != nil {
		return nil, apperrors.NewConflictError(fmt.Sprintf("user with email %s already exists", req.Email))
	}
	
	// Learning: Hash password before storing (security best practice)
	hashedPassword, err := password.HashPassword(req.Password)
	if err != nil {
		return nil, apperrors.NewInternalError(fmt.Errorf("failed to hash password: %w", err))
	}
	
	// Create user entity
	user := &domain.User{
		Email:     req.Email,
		Password:  hashedPassword,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Phone:     req.Phone,
		Role:      "customer", // Default role
		IsVerified: false,
		IsActive:   true,
	}
	
	// Save to database
	if err := s.userRepo.Create(user); err != nil {
		return nil, apperrors.NewInternalError(fmt.Errorf("failed to create user: %w", err))
	}
	
	return user, nil
}

// GetProfile retrieves a user's profile
// Learning: Simple retrieval with error handling
func (s *userServiceImpl) GetProfile(userID uuid.UUID) (*domain.User, error) {
	if userID == uuid.Nil {
		return nil, apperrors.NewValidationError("user ID cannot be empty")
	}
	
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, apperrors.NewInternalError(err)
	}
	
	if user == nil {
		return nil, apperrors.NewNotFoundError("user")
	}
	
	// Learning: Don't return inactive users
	if !user.IsActive {
		return nil, apperrors.NewNotFoundError("user")
	}
	
	return user, nil
}

// UpdateProfile updates a user's profile
// Learning: Business logic for partial updates
func (s *userServiceImpl) UpdateProfile(userID uuid.UUID, req *domain.UpdateProfileRequest) (*domain.User, error) {
	if req == nil {
		return nil, apperrors.NewValidationError("update request cannot be nil")
	}
	
	if userID == uuid.Nil {
		return nil, apperrors.NewValidationError("user ID cannot be empty")
	}
	
	// Fetch existing user
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, apperrors.NewInternalError(err)
	}
	
	if user == nil {
		return nil, apperrors.NewNotFoundError("user")
	}
	
	// Learning: Only update fields that are provided (partial update)
	if req.FirstName != "" {
		user.FirstName = req.FirstName
	}
	
	if req.LastName != "" {
		user.LastName = req.LastName
	}
	
	// Phone can be empty (to clear it)
	user.Phone = req.Phone
	
	// Validate updated user
	if err := user.Validate(); err != nil {
		return nil, apperrors.NewValidationError(fmt.Sprintf("validation failed: %v", err))
	}
	
	// Save changes
	if err := s.userRepo.Update(user); err != nil {
		return nil, apperrors.NewInternalError(fmt.Errorf("failed to update user: %w", err))
	}
	
	return user, nil
}

// ListUsers returns paginated list of users
// Learning: Pagination is important for performance with large datasets
func (s *userServiceImpl) ListUsers(offset, limit int) ([]*domain.User, int64, error) {
	// Learning: Validate pagination parameters
	if offset < 0 {
		return nil, 0, apperrors.NewValidationError("offset cannot be negative")
	}
	
	if limit <= 0 || limit > 100 {
		return nil, 0, apperrors.NewValidationError("limit must be between 1 and 100")
	}
	
	// Get users
	users, err := s.userRepo.List(offset, limit)
	if err != nil {
		return nil, 0, apperrors.NewInternalError(err)
	}
	
	// Get total count
	total, err := s.userRepo.Count()
	if err != nil {
		return nil, 0, apperrors.NewInternalError(err)
	}
	
	return users, total, nil
}

// DeleteUser soft deletes a user
// Learning: Soft delete is safer than hard delete
func (s *userServiceImpl) DeleteUser(userID uuid.UUID) error {
	if userID == uuid.Nil {
		return apperrors.NewValidationError("user ID cannot be empty")
	}
	
	// Verify user exists
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return apperrors.NewInternalError(err)
	}
	
	if user == nil {
		return apperrors.NewNotFoundError("user")
	}
	
	// Delete user (soft delete)
	if err := s.userRepo.Delete(userID); err != nil {
		return apperrors.NewInternalError(fmt.Errorf("failed to delete user: %w", err))
	}
	
	return nil
}

// ChangePassword updates a user's password
// Learning: Password changes require current password verification
func (s *userServiceImpl) ChangePassword(userID uuid.UUID, currentPassword, newPassword string) error {
	if userID == uuid.Nil {
		return apperrors.NewValidationError("user ID cannot be empty")
	}
	
	if currentPassword == "" || newPassword == "" {
		return apperrors.NewValidationError("current and new passwords are required")
	}
	
	// Validate new password strength
	if err := password.IsValidPasswordStrength(newPassword); err != nil {
		return apperrors.NewValidationError(err.Error())
	}
	
	// Get user
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return apperrors.NewInternalError(err)
	}
	
	if user == nil {
		return apperrors.NewNotFoundError("user")
	}
	
	// Verify current password
	if err := password.VerifyPassword(user.Password, currentPassword); err != nil {
		return apperrors.NewUnauthorizedError("current password is incorrect")
	}
	
	// Hash new password
	hashedPassword, err := password.HashPassword(newPassword)
	if err != nil {
		return apperrors.NewInternalError(errors.New("failed to hash password"))
	}
	
	// Update password
	user.Password = hashedPassword
	if err := s.userRepo.Update(user); err != nil {
		return apperrors.NewInternalError(fmt.Errorf("failed to update password: %w", err))
	}
	
	return nil
}

