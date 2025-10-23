package repository

import (
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/misterfancybg/go-micros-market/services/user-service/internal/domain"
	"gorm.io/gorm"
)

// userRepositoryImpl is the GORM implementation of UserRepository
// Learning: The "Impl" suffix indicates this is a concrete implementation
// The struct name starts with lowercase because only the interface is exported
type userRepositoryImpl struct {
	db *gorm.DB
}

// NewUserRepository creates a new instance of UserRepository
// Learning: This is a constructor function that returns an interface type
// Consumers don't know (or care) about the concrete type
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepositoryImpl{
		db: db,
	}
}

// Create creates a new user in the database
// Learning: GORM's Create method automatically:
// - Generates UUID (if configured with default:gen_random_uuid())
// - Sets CreatedAt and UpdatedAt
// - Returns the created record with all fields populated
func (r *userRepositoryImpl) Create(user *domain.User) error {
	if user == nil {
		return errors.New("user cannot be nil")
	}
	
	// Learning: Validate before saving to database
	if err := user.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}
	
	// Learning: db.Create inserts the record and updates the user pointer
	if err := r.db.Create(user).Error; err != nil {
		// Learning: Check for specific database errors
		if strings.Contains(err.Error(), "UNIQUE constraint failed") ||
			strings.Contains(err.Error(), "duplicate key") {
			return fmt.Errorf("user with email %s already exists", user.Email)
		}
		return fmt.Errorf("failed to create user: %w", err)
	}
	
	return nil
}

// FindByEmail finds a user by email address
// Learning: GORM's Where method builds SQL WHERE clause
func (r *userRepositoryImpl) FindByEmail(email string) (*domain.User, error) {
	if email == "" {
		return nil, errors.New("email cannot be empty")
	}
	
	var user domain.User
	
	// Learning: Use LOWER() for case-insensitive search
	// First() returns error if not found, we handle that specially
	err := r.db.Where("LOWER(email) = LOWER(?)", email).First(&user).Error
	
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Learning: Not finding a record is not an error condition
			// Return nil, nil to indicate "not found but no error"
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find user by email: %w", err)
	}
	
	return &user, nil
}

// FindByID finds a user by their UUID
func (r *userRepositoryImpl) FindByID(id uuid.UUID) (*domain.User, error) {
	if id == uuid.Nil {
		return nil, errors.New("id cannot be nil")
	}
	
	var user domain.User
	
	// Learning: First() with primary key is optimized by GORM
	err := r.db.First(&user, "id = ?", id).Error
	
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find user by ID: %w", err)
	}
	
	return &user, nil
}

// Update updates an existing user
// Learning: GORM's Save method updates all fields
func (r *userRepositoryImpl) Update(user *domain.User) error {
	if user == nil {
		return errors.New("user cannot be nil")
	}
	
	if user.ID == uuid.Nil {
		return errors.New("user ID cannot be nil")
	}
	
	// Validate before updating
	if err := user.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}
	
	// Learning: Check if user exists first
	var existingUser domain.User
	if err := r.db.First(&existingUser, "id = ?", user.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("user with ID %s not found", user.ID)
		}
		return fmt.Errorf("failed to find user: %w", err)
	}
	
	// Learning: Save updates all fields
	// Alternative: use Updates() to update only non-zero fields
	if err := r.db.Save(user).Error; err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	
	return nil
}

// Delete performs a soft delete by setting is_active to false
// Learning: Soft delete preserves data for audit trails
func (r *userRepositoryImpl) Delete(id uuid.UUID) error {
	if id == uuid.Nil {
		return errors.New("id cannot be nil")
	}
	
	// Learning: Updates with map to set specific field
	result := r.db.Model(&domain.User{}).
		Where("id = ?", id).
		Update("is_active", false)
	
	if result.Error != nil {
		return fmt.Errorf("failed to delete user: %w", result.Error)
	}
	
	// Learning: RowsAffected tells us if any rows were updated
	if result.RowsAffected == 0 {
		return fmt.Errorf("user with ID %s not found", id)
	}
	
	return nil
}

// List returns a paginated list of users
// Learning: Offset and Limit implement pagination
func (r *userRepositoryImpl) List(offset, limit int) ([]*domain.User, error) {
	var users []*domain.User
	
	// Learning: Find() retrieves multiple records
	// Order by created_at DESC for newest first
	err := r.db.
		Where("is_active = ?", true).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&users).Error
	
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	
	return users, nil
}

// Count returns the total number of active users
func (r *userRepositoryImpl) Count() (int64, error) {
	var count int64
	
	// Learning: Count() is optimized to use SQL COUNT()
	err := r.db.Model(&domain.User{}).
		Where("is_active = ?", true).
		Count(&count).Error
	
	if err != nil {
		return 0, fmt.Errorf("failed to count users: %w", err)
	}
	
	return count, nil
}

// Additional helper methods for the repository

// FindActiveByEmail finds an active user by email
// Learning: You can add domain-specific methods beyond the interface
func (r *userRepositoryImpl) FindActiveByEmail(email string) (*domain.User, error) {
	if email == "" {
		return nil, errors.New("email cannot be empty")
	}
	
	var user domain.User
	
	err := r.db.
		Where("LOWER(email) = LOWER(?) AND is_active = ?", email, true).
		First(&user).Error
	
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find active user: %w", err)
	}
	
	return &user, nil
}

// ExistsByEmail checks if a user with given email exists
// Learning: Use Select("1") for existence checks - more efficient than fetching all fields
func (r *userRepositoryImpl) ExistsByEmail(email string) (bool, error) {
	var exists bool
	
	err := r.db.Model(&domain.User{}).
		Select("count(*) > 0").
		Where("LOWER(email) = LOWER(?)", email).
		Find(&exists).Error
	
	if err != nil {
		return false, fmt.Errorf("failed to check email existence: %w", err)
	}
	
	return exists, nil
}

