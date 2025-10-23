package domain

import (
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User represents a user in the system
// Learning: Struct tags provide metadata for different purposes:
// - `json:"field_name"` - Controls JSON serialization
// - `gorm:"column:field_name"` - Controls database column mapping
// - `validate:"required,email"` - Validation rules
type User struct {
	// Learning: uuid.UUID is a better choice than string for IDs (type safety, validation)
	ID uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	
	// Learning: `validate:"required,email"` ensures field is present and valid email format
	Email string `json:"email" gorm:"uniqueIndex;not null" validate:"required,email"`
	
	// Learning: `json:"-"` means this field is NEVER included in JSON output (security!)
	Password string `json:"-" gorm:"not null" validate:"required"`
	
	FirstName string `json:"first_name" gorm:"not null" validate:"required"`
	LastName  string `json:"last_name" gorm:"not null" validate:"required"`
	
	// Learning: `omitempty` means field is excluded from JSON if empty
	Phone string `json:"phone,omitempty" gorm:""`
	
	// Learning: Default values can be set at database level
	Role string `json:"role" gorm:"default:customer;not null" validate:"required,oneof=customer admin"`
	
	IsVerified bool `json:"is_verified" gorm:"default:false;not null"`
	IsActive   bool `json:"is_active" gorm:"default:true;not null"`
	
	// Learning: time.Time is the standard Go type for timestamps
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// validate is a package-level validator instance
// Learning: Reusing validator instance is more efficient than creating new ones
var validate *validator.Validate

// init runs automatically when package is imported
// Learning: init() is called once per package, perfect for setup
func init() {
	validate = validator.New()
}

// Validate checks if the User struct has valid data
// Learning: Method with pointer receiver (*User) can modify the struct if needed
func (u *User) Validate() error {
	// Learning: validator.Struct() validates all struct tags at once
	return validate.Struct(u)
}

// BeforeSave is a GORM hook that runs before saving to database
// Learning: GORM hooks allow you to run code at specific lifecycle points
// The *gorm.DB parameter is required by GORM's interface but we don't need it here
func (u *User) BeforeSave(tx *gorm.DB) error {
	// Learning: IsZero() checks if time.Time is the zero value (not set)
	if u.CreatedAt.IsZero() {
		u.CreatedAt = time.Now()
	}
	u.UpdatedAt = time.Now()
	
	// Learning: If ID is not set, generate a new UUID
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	
	return nil
}

// TableName specifies the table name for GORM
// Learning: GORM uses pluralized struct names by default, this overrides that
func (u *User) TableName() string {
	return "users"
}

// SanitizeOutput creates a copy of User with sensitive data removed
// Learning: Always sanitize data before sending to API clients
func (u *User) SanitizeOutput() *User {
	// Learning: Creating a new struct copies all fields
	sanitized := *u
	// Clear sensitive fields
	sanitized.Password = ""
	return &sanitized
}

// UserResponse is a DTO (Data Transfer Object) for API responses
// Learning: Separating domain models from API responses gives you flexibility
type UserResponse struct {
	ID         uuid.UUID `json:"id"`
	Email      string    `json:"email"`
	FirstName  string    `json:"first_name"`
	LastName   string    `json:"last_name"`
	Phone      string    `json:"phone,omitempty"`
	Role       string    `json:"role"`
	IsVerified bool      `json:"is_verified"`
	IsActive   bool      `json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
}

// ToResponse converts User to UserResponse
// Learning: Conversion methods make code more explicit and maintainable
func (u *User) ToResponse() *UserResponse {
	return &UserResponse{
		ID:         u.ID,
		Email:      u.Email,
		FirstName:  u.FirstName,
		LastName:   u.LastName,
		Phone:      u.Phone,
		Role:       u.Role,
		IsVerified: u.IsVerified,
		IsActive:   u.IsActive,
		CreatedAt:  u.CreatedAt,
	}
}

// RegisterRequest represents the data needed to register a new user
// Learning: Separate request/response DTOs from domain models
type RegisterRequest struct {
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8"`
	FirstName string `json:"first_name" validate:"required"`
	LastName  string `json:"last_name" validate:"required"`
	Phone     string `json:"phone,omitempty"`
}

// LoginRequest represents login credentials
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// UpdateProfileRequest represents data that can be updated
type UpdateProfileRequest struct {
	FirstName string `json:"first_name,omitempty" validate:"omitempty,min=1"`
	LastName  string `json:"last_name,omitempty" validate:"omitempty,min=1"`
	Phone     string `json:"phone,omitempty"`
}

