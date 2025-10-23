package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/misterfancybg/go-micros-market/services/user-service/config"
	"github.com/misterfancybg/go-micros-market/services/user-service/internal/domain"
	"github.com/misterfancybg/go-micros-market/services/user-service/internal/handler"
	"github.com/misterfancybg/go-micros-market/services/user-service/internal/middleware"
	"github.com/misterfancybg/go-micros-market/services/user-service/internal/repository"
	"github.com/misterfancybg/go-micros-market/services/user-service/internal/service"
	"github.com/misterfancybg/go-micros-market/services/user-service/pkg/jwt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	// Learning: Load .env file if present (for local development)
	_ = godotenv.Load()
	
	// Learning: Load configuration from environment
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}
	
	log.Printf("Starting User Service in %s mode on port %s", cfg.Server.Environment, cfg.Server.Port)
	
	// Learning: Initialize database connection
	db, err := initDatabase(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	
	log.Println("Database connection established")
	
	// Learning: Run database migrations
	if err := runMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	
	log.Println("Database migrations completed")
	
	// Learning: Dependency injection - wire up layers
	// Repository layer
	userRepo := repository.NewUserRepository(db)
	
	// Service layer
	userService := service.NewUserService(userRepo)
	authService := service.NewAuthService(userRepo, cfg.JWT.Secret, cfg.JWT.Expiration)
	
	// Handler layer
	authHandler := handler.NewAuthHandler(userService, authService)
	userHandler := handler.NewUserHandler(userService)
	
	// Middleware
	jwtManager := jwt.NewJWTManager(cfg.JWT.Secret, cfg.JWT.Expiration)
	authMiddleware := middleware.NewAuthMiddleware(jwtManager)
	loggerMiddleware := middleware.NewLoggerMiddleware(log.Default())
	
	// Learning: Create HTTP router using Go 1.22+ ServeMux
	mux := setupRoutes(authHandler, userHandler, authMiddleware, loggerMiddleware)
	
	// Learning: Create HTTP server with timeouts
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      mux,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}
	
	// Learning: Graceful shutdown handling
	// Start server in a goroutine
	go func() {
		log.Printf("Server listening on http://localhost:%s", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()
	
	// Learning: Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	log.Println("Shutting down server...")
	
	// Learning: Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	
	log.Println("Server exited")
}

// initDatabase initializes database connection
// Learning: GORM setup with connection pooling
func initDatabase(cfg *config.Config) (*gorm.DB, error) {
	// Learning: Configure GORM logger based on environment
	var gormLogger logger.Interface
	if cfg.IsDevelopment() {
		gormLogger = logger.Default.LogMode(logger.Info)
	} else {
		gormLogger = logger.Default.LogMode(logger.Error)
	}
	
	// Learning: Connect to PostgreSQL
	db, err := gorm.Open(postgres.Open(cfg.Database.GetDSN()), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	
	// Learning: Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}
	
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)
	
	return db, nil
}

// runMigrations runs database migrations
// Learning: AutoMigrate for development, use proper migrations in production
func runMigrations(db *gorm.DB) error {
	// Learning: GORM AutoMigrate creates/updates tables based on structs
	return db.AutoMigrate(
		&domain.User{},
	)
}

// setupRoutes configures HTTP routes using Go 1.22 ServeMux
// Learning: Go 1.22 adds method-specific routing: "POST /path"
func setupRoutes(
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	authMiddleware *middleware.AuthMiddleware,
	loggerMiddleware *middleware.LoggerMiddleware,
) http.Handler {
	mux := http.NewServeMux()
	
	// Learning: Health check endpoint (no authentication required)
	mux.HandleFunc("GET /health", healthCheckHandler)
	
	// Learning: Public routes - authentication endpoints
	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	
	// Learning: Protected routes - require authentication
	// Go 1.22 ServeMux supports method-specific routing
	mux.Handle("GET /api/v1/users/profile",
		authMiddleware.RequireAuth(http.HandlerFunc(userHandler.GetProfile)))
	
	mux.Handle("PUT /api/v1/users/profile",
		authMiddleware.RequireAuth(http.HandlerFunc(userHandler.UpdateProfile)))
	
	mux.Handle("POST /api/v1/auth/refresh",
		authMiddleware.RequireAuth(http.HandlerFunc(authHandler.RefreshToken)))
	
	mux.Handle("POST /api/v1/auth/logout",
		authMiddleware.RequireAuth(http.HandlerFunc(authHandler.Logout)))
	
	// Learning: Admin-only routes - require admin role
	mux.Handle("GET /api/v1/users",
		authMiddleware.RequireRole("admin")(http.HandlerFunc(userHandler.ListUsers)))
	
	mux.Handle("GET /api/v1/users/{id}",
		authMiddleware.RequireRole("admin")(http.HandlerFunc(userHandler.GetUserByID)))
	
	mux.Handle("DELETE /api/v1/users/{id}",
		authMiddleware.RequireRole("admin")(http.HandlerFunc(userHandler.DeleteUser)))
	
	// Learning: Wrap entire mux with logger middleware
	// This logs all requests including 404s
	return loggerMiddleware.Log(mux)
}

// healthCheckHandler returns server health status
// Learning: Health checks are important for load balancers and orchestration
func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy","service":"user-service"}`))
}

