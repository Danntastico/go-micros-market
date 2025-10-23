# User Service

A production-ready user authentication and management service built with Go, following clean architecture principles and TDD methodology.

## Features

- ✅ User registration with email validation
- ✅ JWT-based authentication
- ✅ Password hashing with bcrypt
- ✅ User profile management
- ✅ Role-based access control (RBAC)
- ✅ Comprehensive test coverage (>80%)
- ✅ Docker support
- ✅ Graceful shutdown
- ✅ Health check endpoints

## Architecture

This service follows clean architecture principles with clear separation of concerns:

```
cmd/api/          - Application entry point
internal/
  ├── domain/     - Business entities and validation
  ├── repository/ - Data access layer (interfaces + implementations)
  ├── service/    - Business logic layer
  ├── handler/    - HTTP handlers (presentation layer)
  └── middleware/ - HTTP middleware (auth, logging)
pkg/              - Reusable packages (jwt, password, response)
config/           - Configuration management
migrations/       - Database migrations
```

## Prerequisites

- Go 1.22+ (for new ServeMux features)
- PostgreSQL 15+
- Docker & Docker Compose (optional, for containerized development)

## Getting Started

### 1. Local Development (without Docker)

```bash
# Install dependencies
go mod download

# Set up environment variables
cp .env.example .env
# Edit .env with your database credentials

# Start PostgreSQL (if not using Docker)
# Create database: user_service_db

# Run the service
go run cmd/api/main.go
```

### 2. Docker Development

```bash
# Start all infrastructure services
cd ../../infrastructure
docker-compose up -d postgres-user redis

# Run the service locally (connects to Docker PostgreSQL)
cd ../services/user-service
go run cmd/api/main.go

# Or build and run with Docker
docker build -t user-service .
docker run -p 8081:8081 --env-file .env user-service
```

## Configuration

Configuration is managed through environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `SERVER_PORT` | HTTP server port | `8081` |
| `ENVIRONMENT` | Environment (development/production) | `development` |
| `DB_HOST` | PostgreSQL host | `localhost` |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_USER` | Database user | `postgres` |
| `DB_PASSWORD` | Database password | `postgres` |
| `DB_NAME` | Database name | `user_service_db` |
| `DB_SSLMODE` | SSL mode | `disable` |
| `JWT_SECRET` | JWT signing secret | `change-in-production` |
| `JWT_EXPIRATION_HOURS` | Token expiration (hours) | `24` |

## API Endpoints

### Public Endpoints (No Authentication Required)

#### Register User
```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "SecurePass123!",
  "first_name": "John",
  "last_name": "Doe",
  "phone": "1234567890"
}

Response: 201 Created
{
  "success": true,
  "data": {
    "id": "uuid",
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "customer",
    "is_verified": false,
    "is_active": true,
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

#### Login
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "SecurePass123!"
}

Response: 200 OK
{
  "success": true,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "type": "Bearer"
  }
}
```

### Protected Endpoints (Require Authentication)

#### Get Profile
```http
GET /api/v1/users/profile
Authorization: Bearer <token>

Response: 200 OK
{
  "success": true,
  "data": {
    "id": "uuid",
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "phone": "1234567890",
    "role": "customer",
    "is_verified": false,
    "is_active": true,
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

#### Update Profile
```http
PUT /api/v1/users/profile
Authorization: Bearer <token>
Content-Type: application/json

{
  "first_name": "Jane",
  "last_name": "Smith",
  "phone": "9876543210"
}

Response: 200 OK
```

#### Refresh Token
```http
POST /api/v1/auth/refresh
Authorization: Bearer <old_token>

Response: 200 OK
{
  "success": true,
  "data": {
    "token": "new_token_here",
    "type": "Bearer"
  }
}
```

### Admin Endpoints (Require Admin Role)

#### List Users
```http
GET /api/v1/users?page=1&per_page=20
Authorization: Bearer <admin_token>

Response: 200 OK
{
  "success": true,
  "data": [...],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 100,
    "total_pages": 5
  }
}
```

#### Get User by ID
```http
GET /api/v1/users/{id}
Authorization: Bearer <admin_token>

Response: 200 OK
```

#### Delete User
```http
DELETE /api/v1/users/{id}
Authorization: Bearer <admin_token>

Response: 204 No Content
```

### Health Check
```http
GET /health

Response: 200 OK
{
  "status": "healthy",
  "service": "user-service"
}
```

## Testing

### Run All Tests
```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Run Specific Test Packages
```bash
# Test domain layer
go test ./internal/domain/...

# Test service layer
go test ./internal/service/...

# Test handlers
go test ./internal/handler/...
```

### Test Coverage Targets
- Overall: >80%
- Domain layer: >90%
- Service layer: >85%
- Handler layer: >75%

## Development Workflow

### 1. Make Changes
```bash
# Create a feature branch
git checkout -b feature/my-feature

# Make your changes following TDD:
# 1. Write tests first
# 2. Run tests (they should fail)
# 3. Implement code
# 4. Run tests (they should pass)
# 5. Refactor if needed
```

### 2. Run Tests
```bash
go test ./...
```

### 3. Run Linter
```bash
golangci-lint run
```

### 4. Build and Run
```bash
go build -o user-service cmd/api/main.go
./user-service
```

## Project Structure Explained

```
user-service/
├── cmd/api/main.go              # Entry point, dependency wiring
├── internal/                    # Private application code
│   ├── domain/                  # Business entities
│   │   ├── user.go             # User entity with validation
│   │   └── user_test.go        # Entity tests
│   ├── repository/              # Data access layer
│   │   ├── user_repository.go      # Interface definition
│   │   ├── user_repository_impl.go # GORM implementation
│   │   └── user_repository_test.go # Repository tests
│   ├── service/                 # Business logic
│   │   ├── user_service.go     # User management logic
│   │   ├── auth_service.go     # Authentication logic
│   │   └── *_test.go           # Service tests
│   ├── handler/                 # HTTP layer
│   │   ├── auth_handler.go     # Auth endpoints
│   │   ├── user_handler.go     # User endpoints
│   │   └── *_test.go           # Handler tests
│   └── middleware/              # HTTP middleware
│       ├── auth_middleware.go  # JWT validation
│       └── logger_middleware.go # Request logging
├── pkg/                         # Reusable packages
│   ├── jwt/                    # JWT utilities
│   ├── password/               # Password hashing
│   └── response/               # HTTP response helpers
├── config/                      # Configuration
│   └── config.go               # Config loading and validation
├── migrations/                  # Database migrations
│   └── 001_create_users_table.sql
├── Dockerfile                   # Container image
├── go.mod                       # Go dependencies
└── README.md                    # This file
```

## Key Learning Concepts

This service demonstrates:

1. **Clean Architecture**: Clear separation of concerns across layers
2. **Test-Driven Development**: Tests written before implementation
3. **Dependency Injection**: Loose coupling through interfaces
4. **Go 1.22 Features**: Method-specific routing with ServeMux
5. **Security Best Practices**: JWT, bcrypt, input validation
6. **RESTful API Design**: Proper HTTP methods and status codes
7. **Error Handling**: Consistent error responses with custom types
8. **Middleware Pattern**: Chainable HTTP middleware
9. **Graceful Shutdown**: Proper cleanup on termination
10. **Configuration Management**: 12-factor app principles

## Troubleshooting

### Database Connection Issues
```bash
# Check PostgreSQL is running
docker ps | grep postgres

# Check connection from host
psql -h localhost -U postgres -d user_service_db

# View logs
docker logs user-service-db
```

### Port Already in Use
```bash
# Find process using port 8081
lsof -i :8081

# Kill process
kill -9 <PID>
```

### JWT Token Issues
- Ensure `JWT_SECRET` is set and consistent
- Check token expiration time
- Verify `Authorization: Bearer <token>` format

## Next Steps

After completing Phase 1, you'll proceed to:

- **Phase 2**: Build Product Service with DynamoDB
- **Phase 3**: Build Order and Payment Services
- **Phase 4**: Add API Gateway
- **Phase 5**: Deploy to AWS
- **Phase 6**: CI/CD and production hardening

## Contributing

This is a learning project. Contributions, suggestions, and improvements are welcome!

## License

MIT License - Use for learning purposes.

