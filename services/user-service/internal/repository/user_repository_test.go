package repository

import (
	"testing"

	"github.com/google/uuid"
	"github.com/misterfancybg/go-micros-market/services/user-service/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// setupTestDB creates an in-memory SQLite database for testing
// Learning: In-memory databases are perfect for tests - fast and isolated
func setupTestDB(t *testing.T) *gorm.DB {
	// Learning: ":memory:" creates SQLite database in RAM
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent), // Quiet during tests
	})
	require.NoError(t, err, "Failed to connect to test database")
	
	// Learning: AutoMigrate creates tables based on struct tags
	err = db.AutoMigrate(&domain.User{})
	require.NoError(t, err, "Failed to migrate test database")
	
	return db
}

// TestNewUserRepository tests repository creation
func TestNewUserRepository(t *testing.T) {
	db := setupTestDB(t)
	
	repo := NewUserRepository(db)
	
	assert.NotNil(t, repo)
}

// TestUserRepository_Create tests user creation
func TestUserRepository_Create(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)
	
	t.Run("create user successfully", func(t *testing.T) {
		user := &domain.User{
			Email:     "test@example.com",
			Password:  "hashed_password",
			FirstName: "John",
			LastName:  "Doe",
			Role:      "customer",
		}
		
		err := repo.Create(user)
		
		assert.NoError(t, err)
		// Learning: GORM sets ID after creation
		assert.NotEqual(t, uuid.Nil, user.ID)
		assert.False(t, user.CreatedAt.IsZero())
		assert.False(t, user.UpdatedAt.IsZero())
	})
	
	t.Run("create duplicate email fails", func(t *testing.T) {
		email := "duplicate@example.com"
		
		user1 := &domain.User{
			Email:     email,
			Password:  "password1",
			FirstName: "User",
			LastName:  "One",
			Role:      "customer",
		}
		
		err := repo.Create(user1)
		require.NoError(t, err)
		
		// Try to create another user with same email
		user2 := &domain.User{
			Email:     email,
			Password:  "password2",
			FirstName: "User",
			LastName:  "Two",
			Role:      "customer",
		}
		
		err = repo.Create(user2)
		// Learning: Unique constraint violation should return error
		assert.Error(t, err)
	})
	
	t.Run("create with nil user returns error", func(t *testing.T) {
		err := repo.Create(nil)
		assert.Error(t, err)
	})
}

// TestUserRepository_FindByEmail tests finding users by email
func TestUserRepository_FindByEmail(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)
	
	// Setup: Create a test user
	testUser := &domain.User{
		Email:     "findme@example.com",
		Password:  "hashed_password",
		FirstName: "Find",
		LastName:  "Me",
		Role:      "customer",
	}
	require.NoError(t, repo.Create(testUser))
	
	t.Run("find existing user", func(t *testing.T) {
		found, err := repo.FindByEmail("findme@example.com")
		
		assert.NoError(t, err)
		assert.NotNil(t, found)
		assert.Equal(t, testUser.Email, found.Email)
		assert.Equal(t, testUser.FirstName, found.FirstName)
		assert.Equal(t, testUser.Password, found.Password)
	})
	
	t.Run("find non-existent user returns nil", func(t *testing.T) {
		found, err := repo.FindByEmail("doesnotexist@example.com")
		
		assert.NoError(t, err, "Not finding a user is not an error")
		assert.Nil(t, found)
	})
	
	t.Run("find with empty email", func(t *testing.T) {
		found, err := repo.FindByEmail("")
		
		assert.Error(t, err)
		assert.Nil(t, found)
	})
	
	t.Run("email search is case-insensitive", func(t *testing.T) {
		found, err := repo.FindByEmail("FINDME@EXAMPLE.COM")
		
		assert.NoError(t, err)
		assert.NotNil(t, found)
	})
}

// TestUserRepository_FindByID tests finding users by ID
func TestUserRepository_FindByID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)
	
	// Setup: Create a test user
	testUser := &domain.User{
		Email:     "findbyid@example.com",
		Password:  "hashed_password",
		FirstName: "Test",
		LastName:  "User",
		Role:      "customer",
	}
	require.NoError(t, repo.Create(testUser))
	
	t.Run("find existing user by ID", func(t *testing.T) {
		found, err := repo.FindByID(testUser.ID)
		
		assert.NoError(t, err)
		assert.NotNil(t, found)
		assert.Equal(t, testUser.ID, found.ID)
		assert.Equal(t, testUser.Email, found.Email)
	})
	
	t.Run("find non-existent user returns nil", func(t *testing.T) {
		randomID := uuid.New()
		found, err := repo.FindByID(randomID)
		
		assert.NoError(t, err)
		assert.Nil(t, found)
	})
	
	t.Run("find with nil UUID", func(t *testing.T) {
		found, err := repo.FindByID(uuid.Nil)
		
		assert.Error(t, err)
		assert.Nil(t, found)
	})
}

// TestUserRepository_Update tests updating users
func TestUserRepository_Update(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)
	
	// Setup: Create a test user
	testUser := &domain.User{
		Email:     "update@example.com",
		Password:  "old_password",
		FirstName: "Old",
		LastName:  "Name",
		Role:      "customer",
	}
	require.NoError(t, repo.Create(testUser))
	
	t.Run("update user successfully", func(t *testing.T) {
		// Modify user
		testUser.FirstName = "New"
		testUser.LastName = "Name"
		testUser.Phone = "1234567890"
		
		err := repo.Update(testUser)
		assert.NoError(t, err)
		
		// Verify changes persisted
		found, err := repo.FindByID(testUser.ID)
		require.NoError(t, err)
		assert.Equal(t, "New", found.FirstName)
		assert.Equal(t, "Name", found.LastName)
		assert.Equal(t, "1234567890", found.Phone)
	})
	
	t.Run("update non-existent user", func(t *testing.T) {
		nonExistent := &domain.User{
			ID:        uuid.New(),
			Email:     "nonexistent@example.com",
			FirstName: "Non",
			LastName:  "Existent",
			Role:      "customer",
		}
		
		err := repo.Update(nonExistent)
		assert.Error(t, err)
	})
	
	t.Run("update with nil user", func(t *testing.T) {
		err := repo.Update(nil)
		assert.Error(t, err)
	})
}

// TestUserRepository_Delete tests user deletion
func TestUserRepository_Delete(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)
	
	// Setup: Create a test user
	testUser := &domain.User{
		Email:     "delete@example.com",
		Password:  "password",
		FirstName: "Delete",
		LastName:  "Me",
		Role:      "customer",
	}
	require.NoError(t, repo.Create(testUser))
	
	t.Run("soft delete user", func(t *testing.T) {
		err := repo.Delete(testUser.ID)
		assert.NoError(t, err)
		
		// User should still exist but be inactive
		found, err := repo.FindByID(testUser.ID)
		require.NoError(t, err)
		assert.NotNil(t, found)
		assert.False(t, found.IsActive, "User should be inactive after deletion")
	})
	
	t.Run("delete non-existent user", func(t *testing.T) {
		err := repo.Delete(uuid.New())
		assert.Error(t, err)
	})
}

// TestUserRepository_List tests listing users with pagination
func TestUserRepository_List(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)
	
	// Setup: Create multiple users
	for i := 0; i < 5; i++ {
		user := &domain.User{
			Email:     uuid.New().String() + "@example.com",
			Password:  "password",
			FirstName: "User",
			LastName:  string(rune('A' + i)),
			Role:      "customer",
		}
		require.NoError(t, repo.Create(user))
	}
	
	t.Run("list first page", func(t *testing.T) {
		users, err := repo.List(0, 3)
		
		assert.NoError(t, err)
		assert.Len(t, users, 3)
	})
	
	t.Run("list second page", func(t *testing.T) {
		users, err := repo.List(3, 3)
		
		assert.NoError(t, err)
		assert.Len(t, users, 2) // Only 2 remaining
	})
	
	t.Run("list with zero limit returns empty", func(t *testing.T) {
		users, err := repo.List(0, 0)
		
		assert.NoError(t, err)
		assert.Empty(t, users)
	})
}

// TestUserRepository_Count tests counting users
func TestUserRepository_Count(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)
	
	// Initially should be 0
	count, err := repo.Count()
	require.NoError(t, err)
	assert.Equal(t, int64(0), count)
	
	// Create 3 users
	for i := 0; i < 3; i++ {
		user := &domain.User{
			Email:     uuid.New().String() + "@example.com",
			Password:  "password",
			FirstName: "User",
			LastName:  "Test",
			Role:      "customer",
		}
		require.NoError(t, repo.Create(user))
	}
	
	// Should now be 3
	count, err = repo.Count()
	require.NoError(t, err)
	assert.Equal(t, int64(3), count)
}

