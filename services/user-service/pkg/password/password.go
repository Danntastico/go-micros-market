// Package password provides password hashing and verification utilities
// Learning: bcrypt is the industry-standard algorithm for password hashing
package password

import (
	"errors"
	"fmt"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

// Cost is the bcrypt cost parameter
// Learning: Higher cost = more secure but slower. 12-14 is recommended for production
const DefaultCost = 12

// HashPassword hashes a password using bcrypt
// Learning: bcrypt automatically handles salt generation
// The returned hash contains: algorithm version, cost, salt, and hash all in one string
func HashPassword(password string) (string, error) {
	if password == "" {
		return "", errors.New("password cannot be empty")
	}

	// Learning: GenerateFromPassword does:
	// 1. Generates a random salt
	// 2. Hashes password + salt using bcrypt algorithm
	// 3. Returns base64-encoded string with all info needed to verify later
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}

	return string(hashedBytes), nil
}

// VerifyPassword compares a hashed password with a plain text password
// Learning: bcrypt.CompareHashAndPassword extracts the salt from the hash
// and recomputes the hash with the provided password to compare
func VerifyPassword(hashedPassword, password string) error {
	// Learning: CompareHashAndPassword returns nil if they match, error otherwise
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

// CheckPasswordHash is an alias for VerifyPassword with boolean return
// Learning: Provides a more intuitive API for some use cases
func CheckPasswordHash(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

// IsValidPasswordStrength checks if password meets security requirements
// Learning: Always validate password strength before hashing
func IsValidPasswordStrength(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters long")
	}

	var (
		hasUpper   bool
		hasLower   bool
		hasNumber  bool
		hasSpecial bool
	)

	// Learning: Range over string iterates runes (unicode code points), not bytes
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	if !hasUpper {
		return errors.New("password must contain at least one uppercase letter")
	}
	if !hasLower {
		return errors.New("password must contain at least one lowercase letter")
	}
	if !hasNumber {
		return errors.New("password must contain at least one number")
	}
	if !hasSpecial {
		return errors.New("password must contain at least one special character")
	}

	return nil
}

