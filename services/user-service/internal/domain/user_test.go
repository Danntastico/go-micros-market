package domain

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// TestUser_JSONMarshaling tests that User struct properly marshals to JSON
// Learning: JSON tags control how structs are serialized
func TestUser_JSONMarshaling(t *testing.T) {
	user := &User{
		ID:        uuid.New(),
		Email:     "test@example.com",
		Password:  "hashed_password_here",
		FirstName: "John",
		LastName:  "Doe",
		Phone:     "1234567890",
		Role:      "customer",
		IsVerified: false,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(user)
	assert.NoError(t, err, "Should marshal without error")

	// Learning: Password should NOT appear in JSON due to `json:"-"` tag
	var result map[string]interface{}
	err = json.Unmarshal(jsonData, &result)
	assert.NoError(t, err)
	
	_, hasPassword := result["password"]
	assert.False(t, hasPassword, "Password field should be omitted from JSON")
	
	assert.Equal(t, user.Email, result["email"])
	assert.Equal(t, user.FirstName, result["first_name"])
}

// TestUser_JSONUnmarshaling tests that we can unmarshal JSON into User struct
func TestUser_JSONUnmarshaling(t *testing.T) {
	jsonStr := `{
		"email": "test@example.com",
		"first_name": "Jane",
		"last_name": "Smith",
		"phone": "0987654321",
		"role": "admin"
	}`

	var user User
	err := json.Unmarshal([]byte(jsonStr), &user)
	
	assert.NoError(t, err, "Should unmarshal without error")
	assert.Equal(t, "test@example.com", user.Email)
	assert.Equal(t, "Jane", user.FirstName)
	assert.Equal(t, "Smith", user.LastName)
	assert.Equal(t, "admin", user.Role)
}

// TestUser_TableDrivenValidation demonstrates table-driven tests
// Learning: Table-driven tests are idiomatic in Go for testing multiple scenarios
func TestUser_Validation(t *testing.T) {
	tests := []struct {
		name    string
		user    User
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid user",
			user: User{
				Email:     "valid@example.com",
				Password:  "hashedpass",
				FirstName: "John",
				LastName:  "Doe",
				Role:      "customer",
			},
			wantErr: false,
		},
		{
			name: "invalid email format",
			user: User{
				Email:     "notanemail",
				Password:  "hashedpass",
				FirstName: "John",
				LastName:  "Doe",
				Role:      "customer",
			},
			wantErr: true,
			errMsg:  "email",
		},
		{
			name: "empty email",
			user: User{
				Email:     "",
				Password:  "hashedpass",
				FirstName: "John",
				LastName:  "Doe",
				Role:      "customer",
			},
			wantErr: true,
			errMsg:  "email",
		},
		{
			name: "empty first name",
			user: User{
				Email:     "test@example.com",
				Password:  "hashedpass",
				FirstName: "",
				LastName:  "Doe",
				Role:      "customer",
			},
			wantErr: true,
			errMsg:  "first_name",
		},
	}

	// Learning: Range over test cases - this is the table-driven test pattern
	for _, tt := range tests {
		// Learning: t.Run creates a sub-test for each case
		t.Run(tt.name, func(t *testing.T) {
			err := tt.user.Validate()
			
			if tt.wantErr {
				assert.Error(t, err, "Expected validation error for: %s", tt.name)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err, "Expected no validation error for: %s", tt.name)
			}
		})
	}
}

// TestUser_BeforeSave tests the GORM hook that runs before saving
func TestUser_BeforeSave(t *testing.T) {
	user := &User{
		Email:     "test@example.com",
		FirstName: "John",
		LastName:  "Doe",
	}

	// CreatedAt and UpdatedAt should be zero initially
	assert.True(t, user.CreatedAt.IsZero())
	assert.True(t, user.UpdatedAt.IsZero())

	// Call BeforeSave hook (normally called by GORM automatically)
	err := user.BeforeSave(nil)
	assert.NoError(t, err)

	// After BeforeSave, timestamps should be set
	assert.False(t, user.CreatedAt.IsZero(), "CreatedAt should be set")
	assert.False(t, user.UpdatedAt.IsZero(), "UpdatedAt should be set")
}

// TestUser_SanitizeOutput tests that sensitive data is removed for API responses
func TestUser_SanitizeOutput(t *testing.T) {
	user := &User{
		ID:        uuid.New(),
		Email:     "test@example.com",
		Password:  "this_should_be_removed",
		FirstName: "John",
		LastName:  "Doe",
		Role:      "customer",
	}

	sanitized := user.SanitizeOutput()

	assert.Equal(t, user.ID, sanitized.ID)
	assert.Equal(t, user.Email, sanitized.Email)
	assert.Empty(t, sanitized.Password, "Password should be empty in sanitized output")
	assert.Equal(t, user.FirstName, sanitized.FirstName)
}

