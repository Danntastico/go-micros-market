package password

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestHashPassword tests password hashing functionality
// Learning: Hashing is one-way - you can't reverse it to get original password
func TestHashPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{
			name:     "valid password",
			password: "MySecurePassword123!",
			wantErr:  false,
		},
		{
			name:     "short password",
			password: "short",
			wantErr:  false, // Hashing works, validation is separate
		},
		{
			name:     "empty password",
			password: "",
			wantErr:  true, // bcrypt doesn't allow empty passwords
		},
		{
			name:     "very long password",
			password: string(make([]byte, 73)), // bcrypt max is 72 bytes
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := HashPassword(tt.password)
			
			if tt.wantErr {
				assert.Error(t, err)
				assert.Empty(t, hash)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, hash)
				
				// Learning: Hash should NEVER equal the original password
				assert.NotEqual(t, tt.password, hash)
				
				// Learning: bcrypt hashes start with "$2a$" or similar
				assert.Contains(t, hash, "$2a$")
			}
		})
	}
}

// TestHashPassword_UniqueHashes tests that same password generates different hashes
// Learning: bcrypt includes a random salt, so same password → different hash each time
func TestHashPassword_UniqueHashes(t *testing.T) {
	password := "SamePassword123!"
	
	hash1, err := HashPassword(password)
	assert.NoError(t, err)
	
	hash2, err := HashPassword(password)
	assert.NoError(t, err)
	
	// Learning: Two hashes of same password should be DIFFERENT (due to salt)
	assert.NotEqual(t, hash1, hash2, "Same password should produce different hashes")
	
	// But both should verify successfully
	assert.NoError(t, VerifyPassword(hash1, password))
	assert.NoError(t, VerifyPassword(hash2, password))
}

// TestVerifyPassword tests password verification
func TestVerifyPassword(t *testing.T) {
	correctPassword := "CorrectPassword123!"
	wrongPassword := "WrongPassword456!"
	
	// Hash the correct password
	hash, err := HashPassword(correctPassword)
	assert.NoError(t, err)
	
	tests := []struct {
		name     string
		hash     string
		password string
		wantErr  bool
	}{
		{
			name:     "correct password",
			hash:     hash,
			password: correctPassword,
			wantErr:  false,
		},
		{
			name:     "wrong password",
			hash:     hash,
			password: wrongPassword,
			wantErr:  true,
		},
		{
			name:     "empty password",
			hash:     hash,
			password: "",
			wantErr:  true,
		},
		{
			name:     "invalid hash format",
			hash:     "not-a-valid-bcrypt-hash",
			password: correctPassword,
			wantErr:  true,
		},
		{
			name:     "empty hash",
			hash:     "",
			password: correctPassword,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := VerifyPassword(tt.hash, tt.password)
			
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// BenchmarkHashPassword benchmarks password hashing performance
// Learning: Benchmark functions start with "Benchmark" and take *testing.B
func BenchmarkHashPassword(b *testing.B) {
	password := "BenchmarkPassword123!"
	
	// Learning: b.N is automatically adjusted to run for ~1 second
	for i := 0; i < b.N; i++ {
		_, _ = HashPassword(password)
	}
}

// BenchmarkVerifyPassword benchmarks password verification
func BenchmarkVerifyPassword(b *testing.B) {
	password := "BenchmarkPassword123!"
	hash, _ := HashPassword(password)
	
	b.ResetTimer() // Don't include hash generation in benchmark
	
	for i := 0; i < b.N; i++ {
		_ = VerifyPassword(hash, password)
	}
}

