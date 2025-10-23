package jwt

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var (
	// ErrInvalidToken is returned when token is invalid
	ErrInvalidToken = errors.New("invalid token")
	
	// ErrExpiredToken is returned when token has expired
	ErrExpiredToken = errors.New("token has expired")
	
	// ErrEmptyToken is returned when token string is empty
	ErrEmptyToken = errors.New("token is empty")
	
	// ErrInvalidAuthHeader is returned when Authorization header format is invalid
	ErrInvalidAuthHeader = errors.New("invalid authorization header format")
)

// Claims represents the JWT claims for our application
// Learning: Claims are the payload of the JWT - the actual data we want to transmit
type Claims struct {
	UserID uuid.UUID `json:"user_id"`
	Email  string    `json:"email"`
	Role   string    `json:"role"`
	
	// Learning: Standard JWT claims (from jwt.RegisteredClaims)
	ExpiresAt int64 `json:"exp"` // Expiration time (Unix timestamp)
	IssuedAt  int64 `json:"iat"` // Issued at time
	
	// Learning: We embed jwt.RegisteredClaims to get standard validation
	jwt.RegisteredClaims
}

// Valid implements jwt.Claims interface
// Learning: This method is called during token validation
func (c Claims) Valid() error {
	now := time.Now().Unix()
	
	// Check if token has expired
	if c.ExpiresAt < now {
		return ErrExpiredToken
	}
	
	// Check if token was issued in the future (clock skew attack)
	if c.IssuedAt > now {
		return errors.New("token used before issued")
	}
	
	return nil
}

// JWTManager handles JWT operations
// Learning: Manager pattern encapsulates configuration and operations
type JWTManager struct {
	secretKey     string
	tokenDuration time.Duration
}

// NewJWTManager creates a new JWT manager
// Learning: Constructor pattern for initialization
//
// Example usage:
//
//	jwtManager := jwt.NewJWTManager("my-secret-key", 24*time.Hour)
func NewJWTManager(secretKey string, tokenDuration time.Duration) *JWTManager {
	return &JWTManager{
		secretKey:     secretKey,
		tokenDuration: tokenDuration,
	}
}

// GenerateToken creates a new JWT token for a user
// Learning: This is called when user successfully logs in
//
// Example usage:
//
//	token, err := jwtManager.GenerateToken(user.ID, user.Email, user.Role)
//	if err != nil {
//	    return err
//	}
//	// Return token to client
func (m *JWTManager) GenerateToken(userID uuid.UUID, email, role string) (string, error) {
	now := time.Now()
	expiresAt := now.Add(m.tokenDuration)
	
	// Learning: Create claims with user data
	claims := Claims{
		UserID:    userID,
		Email:     email,
		Role:      role,
		ExpiresAt: expiresAt.Unix(),
		IssuedAt:  now.Unix(),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	
	// Learning: Create token with HS256 algorithm (HMAC with SHA-256)
	// HS256 is symmetric - same key for signing and verification
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	
	// Learning: Sign token with secret key
	// The signature prevents tampering - if anyone modifies the token,
	// the signature won't match and validation will fail
	signedToken, err := token.SignedString([]byte(m.secretKey))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}
	
	return signedToken, nil
}

// ValidateToken validates a JWT token and returns the claims
// Learning: This is called on every protected API request
//
// Example usage:
//
//	claims, err := jwtManager.ValidateToken(tokenString)
//	if err != nil {
//	    // Token is invalid - return 401 Unauthorized
//	    return err
//	}
//	// Token is valid - use claims.UserID to identify user
func (m *JWTManager) ValidateToken(tokenString string) (*Claims, error) {
	if tokenString == "" {
		return nil, ErrEmptyToken
	}
	
	// Learning: Parse and validate token in one step
	token, err := jwt.ParseWithClaims(
		tokenString,
		&Claims{},
		// Learning: This function is called to get the key for verification
		func(token *jwt.Token) (interface{}, error) {
			// Learning: Verify signing method to prevent algorithm substitution attack
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(m.secretKey), nil
		},
	)
	
	if err != nil {
		// Learning: Check for specific JWT errors
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	
	// Learning: Extract claims from token
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}
	
	// Additional validation
	if err := claims.Valid(); err != nil {
		return nil, err
	}
	
	return claims, nil
}

// ExtractTokenFromHeader extracts JWT token from Authorization header
// Learning: Standard format is "Authorization: Bearer <token>"
//
// Example usage:
//
//	authHeader := r.Header.Get("Authorization")
//	token, err := jwt.ExtractTokenFromHeader(authHeader)
func ExtractTokenFromHeader(authHeader string) (string, error) {
	if authHeader == "" {
		return "", ErrInvalidAuthHeader
	}
	
	// Learning: strings.Fields splits by whitespace and removes extra spaces
	parts := strings.Fields(authHeader)
	
	// Learning: We expect exactly 2 parts: "Bearer" and the token
	if len(parts) != 2 {
		return "", ErrInvalidAuthHeader
	}
	
	// Learning: Check the auth scheme (should be "Bearer")
	if parts[0] != "Bearer" {
		return "", fmt.Errorf("%w: expected Bearer scheme", ErrInvalidAuthHeader)
	}
	
	token := parts[1]
	if token == "" {
		return "", fmt.Errorf("%w: token is empty", ErrInvalidAuthHeader)
	}
	
	return token, nil
}

// RefreshToken creates a new token with extended expiration
// Learning: Refresh tokens allow users to stay logged in without re-entering password
// Note: In production, you'd typically use a separate refresh token with longer expiration
func (m *JWTManager) RefreshToken(oldTokenString string) (string, error) {
	// Validate old token first
	claims, err := m.ValidateToken(oldTokenString)
	if err != nil {
		// Learning: Don't allow refreshing invalid tokens
		return "", fmt.Errorf("cannot refresh invalid token: %w", err)
	}
	
	// Generate new token with same user data
	return m.GenerateToken(claims.UserID, claims.Email, claims.Role)
}

