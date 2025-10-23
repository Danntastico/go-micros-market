package repository

import (
	"github.com/google/uuid"
	"github.com/misterfancybg/go-micros-market/services/user-service/internal/domain"
)

// UserRepository defines the interface for user data operations
// Learning: Interfaces define contracts - what methods must be implemented
// This allows us to swap implementations (GORM, MongoDB, mock, etc.) without changing code
type UserRepository interface {
	// Create creates a new user in the database
	Create(user *domain.User) error
	
	// FindByEmail finds a user by email address
	// Returns nil, nil if user not found (not an error)
	FindByEmail(email string) (*domain.User, error)
	
	// FindByID finds a user by their ID
	// Returns nil, nil if user not found
	FindByID(id uuid.UUID) (*domain.User, error)
	
	// Update updates an existing user
	Update(user *domain.User) error
	
	// Delete soft deletes a user (sets is_active to false)
	Delete(id uuid.UUID) error
	
	// List returns paginated list of users
	List(offset, limit int) ([]*domain.User, error)
	
	// Count returns total number of users
	Count() (int64, error)
}

// Learning: By programming to an interface instead of a concrete type,
// we gain several benefits:
// 1. Easy to test - create mock implementations
// 2. Flexibility - swap databases without changing business logic
// 3. Dependency Inversion - high-level code doesn't depend on low-level details

