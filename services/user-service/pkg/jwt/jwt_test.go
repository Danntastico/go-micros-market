package jwt

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// TestNewJWTManager tests JWT manager creation
func TestNewJWTManager(t *testing.T) {
	secret := "test-secret-key"
	expiration := 24 * time.Hour
	
	manager := NewJWTManager(secret, expiration)
	
	assert.NotNil(t, manager)
	assert.Equal(t, secret, manager.secretKey)
	assert.Equal(t, expiration, manager.tokenDuration)
}

// TestGenerateToken tests JWT token generation
// Learning: JWT tokens contain claims (user data) that can be verified
func TestGenerateToken(t *testing.T) {
	manager := NewJWTManager("test-secret", 24*time.Hour)
	
	userID := uuid.New()
	email := "test@example.com"
	role := "customer"
	
	token, err := manager.GenerateToken(userID, email, role)
	
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
	
	// Learning: JWT tokens have 3 parts separated by dots: header.payload.signature
	// Example: eyJhbGc.eyJzdWI.SflKxwRJ
	assert.Contains(t, token, ".")
}

// TestValidateToken tests token validation with valid token
func TestValidateToken(t *testing.T) {
	manager := NewJWTManager("test-secret", 24*time.Hour)
	
	userID := uuid.New()
	email := "test@example.com"
	role := "admin"
	
	// Generate a token
	token, err := manager.GenerateToken(userID, email, role)
	assert.NoError(t, err)
	
	// Validate the token
	claims, err := manager.ValidateToken(token)
	
	assert.NoError(t, err)
	assert.NotNil(t, claims)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, email, claims.Email)
	assert.Equal(t, role, claims.Role)
}

// TestValidateToken_InvalidToken tests validation with invalid tokens
func TestValidateToken_InvalidToken(t *testing.T) {
	manager := NewJWTManager("test-secret", 24*time.Hour)
	
	tests := []struct {
		name    string
		token   string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "empty token",
			token:   "",
			wantErr: true,
			errMsg:  "empty",
		},
		{
			name:    "malformed token",
			token:   "not.a.valid.jwt",
			wantErr: true,
		},
		{
			name:    "random string",
			token:   "completely-invalid-token",
			wantErr: true,
		},
		{
			name: "token with wrong signature",
			// This is a valid JWT structure but signed with different key
			token:   "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, err := manager.ValidateToken(tt.token)
			
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, claims)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, claims)
			}
		})
	}
}

// TestValidateToken_ExpiredToken tests that expired tokens are rejected
// Learning: Token expiration is a security feature
func TestValidateToken_ExpiredToken(t *testing.T) {
	// Create manager with very short expiration
	manager := NewJWTManager("test-secret", 1*time.Millisecond)
	
	userID := uuid.New()
	token, err := manager.GenerateToken(userID, "test@example.com", "customer")
	assert.NoError(t, err)
	
	// Wait for token to expire
	time.Sleep(10 * time.Millisecond)
	
	// Try to validate expired token
	claims, err := manager.ValidateToken(token)
	
	assert.Error(t, err)
	assert.Nil(t, claims)
	assert.Contains(t, err.Error(), "expired")
}

// TestValidateToken_DifferentSecret tests that tokens from different secrets fail
// Learning: Signature verification prevents token tampering
func TestValidateToken_DifferentSecret(t *testing.T) {
	manager1 := NewJWTManager("secret-1", 24*time.Hour)
	manager2 := NewJWTManager("secret-2", 24*time.Hour)
	
	// Generate token with manager1
	token, err := manager1.GenerateToken(uuid.New(), "test@example.com", "customer")
	assert.NoError(t, err)
	
	// Try to validate with manager2 (different secret)
	claims, err := manager2.ValidateToken(token)
	
	assert.Error(t, err, "Token should fail validation with different secret")
	assert.Nil(t, claims)
}

// TestClaims_Valid tests custom claims validation
func TestClaims_Valid(t *testing.T) {
	now := time.Now()
	
	tests := []struct {
		name    string
		claims  Claims
		wantErr bool
	}{
		{
			name: "valid claims",
			claims: Claims{
				UserID: uuid.New(),
				Email:  "test@example.com",
				Role:   "customer",
				ExpiresAt: now.Add(1 * time.Hour).Unix(),
				IssuedAt:  now.Unix(),
			},
			wantErr: false,
		},
		{
			name: "expired claims",
			claims: Claims{
				UserID: uuid.New(),
				Email:  "test@example.com",
				Role:   "customer",
				ExpiresAt: now.Add(-1 * time.Hour).Unix(), // In the past
				IssuedAt:  now.Unix(),
			},
			wantErr: true,
		},
		{
			name: "future issued time",
			claims: Claims{
				UserID: uuid.New(),
				Email:  "test@example.com",
				Role:   "customer",
				ExpiresAt: now.Add(1 * time.Hour).Unix(),
				IssuedAt:  now.Add(2 * time.Hour).Unix(), // Future
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.claims.Valid()
			
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestExtractTokenFromHeader tests token extraction from HTTP header
func TestExtractTokenFromHeader(t *testing.T) {
	tests := []struct {
		name      string
		header    string
		wantToken string
		wantErr   bool
	}{
		{
			name:      "valid bearer token",
			header:    "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
			wantToken: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
			wantErr:   false,
		},
		{
			name:      "missing Bearer prefix",
			header:    "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
			wantToken: "",
			wantErr:   true,
		},
		{
			name:      "empty header",
			header:    "",
			wantToken: "",
			wantErr:   true,
		},
		{
			name:      "only Bearer",
			header:    "Bearer",
			wantToken: "",
			wantErr:   true,
		},
		{
			name:      "Bearer with extra spaces",
			header:    "Bearer    token-here",
			wantToken: "token-here",
			wantErr:   false,
		},
		{
			name:      "lowercase bearer",
			header:    "bearer token-here",
			wantToken: "",
			wantErr:   true, // Should be case-sensitive
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := ExtractTokenFromHeader(tt.header)
			
			if tt.wantErr {
				assert.Error(t, err)
				assert.Empty(t, token)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantToken, token)
			}
		})
	}
}

