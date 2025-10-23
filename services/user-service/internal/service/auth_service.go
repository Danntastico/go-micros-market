package service

import (
	"fmt"
	"time"

	"github.com/misterfancybg/go-micros-market/services/user-service/internal/domain"
	"github.com/misterfancybg/go-micros-market/services/user-service/internal/repository"
	"github.com/misterfancybg/go-micros-market/services/user-service/pkg/jwt"
	"github.com/misterfancybg/go-micros-market/services/user-service/pkg/password"
	apperrors "github.com/misterfancybg/go-micros-market/shared/pkg/errors"
)

// AuthService handles authentication-related operations
// Learning: Separate auth logic from user management for better separation of concerns
type AuthService interface {
	// Login authenticates a user and returns a JWT token
	Login(req *domain.LoginRequest) (string, error)
	
	// ValidateToken validates a JWT token and returns claims
	ValidateToken(token string) (*jwt.Claims, error)
	
	// RefreshToken generates a new token from an existing valid token
	RefreshToken(oldToken string) (string, error)
}

// authServiceImpl implements AuthService
type authServiceImpl struct {
	userRepo   repository.UserRepository
	jwtManager *jwt.JWTManager
}

// NewAuthService creates a new authentication service
// Learning: Constructor receives dependencies (DI pattern)
func NewAuthService(userRepo repository.UserRepository, jwtSecret string, tokenExpiration time.Duration) AuthService {
	return &authServiceImpl{
		userRepo:   userRepo,
		jwtManager: jwt.NewJWTManager(jwtSecret, tokenExpiration),
	}
}

// Login authenticates a user and returns a JWT token
// Learning: Login process:
// 1. Validate input
// 2. Find user by email
// 3. Verify password
// 4. Check user status
// 5. Generate JWT token
func (s *authServiceImpl) Login(req *domain.LoginRequest) (string, error) {
	if req == nil {
		return "", apperrors.NewValidationError("login request cannot be nil")
	}
	
	// Learning: Validate request structure
	loginReq := &domain.User{Email: req.Email}
	if err := loginReq.Validate(); err != nil {
		return "", apperrors.NewValidationError("invalid email format")
	}
	
	if req.Password == "" {
		return "", apperrors.NewValidationError("password is required")
	}
	
	// Learning: Find user by email
	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return "", apperrors.NewInternalError(err)
	}
	
	// Learning: Don't reveal whether email exists or password is wrong
	// Always return same generic error for security
	if user == nil {
		return "", apperrors.NewUnauthorizedError("invalid credentials")
	}
	
	// Learning: Check if user account is active
	if !user.IsActive {
		return "", apperrors.NewUnauthorizedError("account is inactive")
	}
	
	// Learning: Verify password
	if err := password.VerifyPassword(user.Password, req.Password); err != nil {
		// Don't reveal that password is wrong - generic error
		return "", apperrors.NewUnauthorizedError("invalid credentials")
	}
	
	// Learning: Generate JWT token with user information
	token, err := s.jwtManager.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		return "", apperrors.NewInternalError(fmt.Errorf("failed to generate token: %w", err))
	}
	
	return token, nil
}

// ValidateToken validates a JWT token and returns the claims
// Learning: This is called by authentication middleware
func (s *authServiceImpl) ValidateToken(tokenString string) (*jwt.Claims, error) {
	if tokenString == "" {
		return nil, apperrors.NewUnauthorizedError("token is required")
	}
	
	claims, err := s.jwtManager.ValidateToken(tokenString)
	if err != nil {
		// Learning: JWT validation errors are authentication errors
		return nil, apperrors.NewUnauthorizedError("invalid or expired token")
	}
	
	return claims, nil
}

// RefreshToken generates a new token from an existing valid token
// Learning: Token refresh allows extending sessions without re-authentication
// In production, you might want separate refresh tokens with longer expiration
func (s *authServiceImpl) RefreshToken(oldToken string) (string, error) {
	if oldToken == "" {
		return "", apperrors.NewUnauthorizedError("token is required")
	}
	
	// Learning: Validate the old token first
	claims, err := s.jwtManager.ValidateToken(oldToken)
	if err != nil {
		return "", apperrors.NewUnauthorizedError("invalid or expired token")
	}
	
	// Learning: Verify user still exists and is active
	user, err := s.userRepo.FindByID(claims.UserID)
	if err != nil {
		return "", apperrors.NewInternalError(err)
	}
	
	if user == nil {
		return "", apperrors.NewUnauthorizedError("user not found")
	}
	
	if !user.IsActive {
		return "", apperrors.NewUnauthorizedError("account is inactive")
	}
	
	// Learning: Generate new token with same claims
	newToken, err := s.jwtManager.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		return "", apperrors.NewInternalError(fmt.Errorf("failed to generate token: %w", err))
	}
	
	return newToken, nil
}

// Additional methods for future use

// Logout would typically involve:
// 1. Adding token to a blacklist (in Redis)
// 2. Client removes token from storage
// For stateless JWT, client-side removal is usually sufficient
func (s *authServiceImpl) Logout(token string) error {
	// Learning: With stateless JWT, logout is typically client-side
	// In production, you might:
	// - Add token to Redis blacklist
	// - Track token revocation
	// - Use short-lived access tokens + long-lived refresh tokens
	
	// For now, this is a placeholder
	// The client should remove the token from storage
	return nil
}

// VerifyEmail would mark a user's email as verified
// Typically called after user clicks verification link
func (s *authServiceImpl) VerifyEmail(userID string) error {
	// Learning: Email verification is important for security
	// Implementation would:
	// 1. Generate unique token sent via email
	// 2. Store token with expiration
	// 3. User clicks link with token
	// 4. Verify token and mark email as verified
	
	// Placeholder for future implementation
	return nil
}

// RequestPasswordReset initiates password reset process
func (s *authServiceImpl) RequestPasswordReset(email string) error {
	// Learning: Password reset process:
	// 1. Find user by email
	// 2. Generate unique reset token
	// 3. Store token with expiration (e.g., 1 hour)
	// 4. Send email with reset link
	// 5. User clicks link and submits new password
	// 6. Validate token and update password
	
	// Placeholder for future implementation
	return nil
}

