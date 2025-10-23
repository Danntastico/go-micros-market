# User Service - Complete Testing Guide

This guide shows you **exactly** how to test the User Service step-by-step.

## Quick Test (Unit Tests Only - No Setup Required)

If Go is installed, you can run tests immediately without any infrastructure:

```bash
cd /home/misterfancybg/Documents/golang/go-micros-market/services/user-service

# Check if Go is installed
go version

# If not installed, install Go first (see below)

# Download dependencies
go mod download

# Run all tests
go test ./...

# Expected output:
# ok      github.com/misterfancybg/go-micros-market/services/user-service/internal/domain
# ok      github.com/misterfancybg/go-micros-market/services/user-service/pkg/password
# ... etc
```

**That's it!** The tests use in-memory SQLite, so they run without PostgreSQL.

---

## Full Service Test (With PostgreSQL & API)

To actually run the service and test the API:

### Prerequisites Check

```bash
# 1. Check Go
go version
# Should show: go version go1.22.x

# 2. Check Docker
docker --version
# Should show: Docker version 24.x or higher

# 3. Check Docker permissions
docker ps
# Should NOT show permission denied
```

### Setup (First Time Only)

#### Option A: If Docker Shows Permission Denied

```bash
# Add yourself to docker group
sudo usermod -aG docker $USER

# Reload groups (or logout/login)
newgrp docker

# Test again
docker ps
```

#### Option B: Use sudo (Quick Fix)

```bash
# Just prefix docker commands with sudo
sudo docker compose up -d postgres-user
```

### Start the Infrastructure

```bash
cd /home/misterfancybg/Documents/golang/go-micros-market/infrastructure

# Start PostgreSQL and Redis
docker compose up -d postgres-user redis

# Or with sudo if needed
sudo docker compose up -d postgres-user redis

# Verify containers are running
docker ps
# Should see: user-service-db and microservices-redis

# Check PostgreSQL logs
docker logs user-service-db
# Should see: "database system is ready to accept connections"
```

### Run the Service

```bash
cd /home/misterfancybg/Documents/golang/go-micros-market/services/user-service

# Copy environment file (first time only)
cp env.example .env

# Run the service
go run cmd/api/main.go

# Expected output:
# Starting User Service in development mode on port 8081
# Database connection established
# Database migrations completed
# Server listening on http://localhost:8081
```

**Keep this terminal open!** The service is now running.

---

## Test the API

Open a **new terminal** and run these commands:

### 1. Health Check

```bash
curl http://localhost:8081/health
```

**Expected Response:**
```json
{"status":"healthy","service":"user-service"}
```

### 2. Register a User

```bash
curl -X POST http://localhost:8081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "SecurePass123!",
    "first_name": "John",
    "last_name": "Doe"
  }'
```

**Expected Response (201 Created):**
```json
{
  "success": true,
  "data": {
    "id": "uuid-here",
    "email": "test@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "customer",
    "is_verified": false,
    "is_active": true,
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

### 3. Login

```bash
curl -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "SecurePass123!"
  }'
```

**Expected Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "type": "Bearer"
  }
}
```

**Copy the token!** You'll need it for authenticated requests.

### 4. Get Profile (Requires Token)

```bash
# Replace YOUR_TOKEN_HERE with the token from login response
TOKEN="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."

curl http://localhost:8081/api/v1/users/profile \
  -H "Authorization: Bearer $TOKEN"
```

**Expected Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "id": "uuid-here",
    "email": "test@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "phone": "",
    "role": "customer",
    "is_verified": false,
    "is_active": true,
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

### 5. Update Profile

```bash
curl -X PUT http://localhost:8081/api/v1/users/profile \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "Jane",
    "last_name": "Smith",
    "phone": "1234567890"
  }'
```

**Expected Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "first_name": "Jane",
    "last_name": "Smith",
    "phone": "1234567890",
    ...
  }
}
```

### 6. Test Invalid Token

```bash
curl http://localhost:8081/api/v1/users/profile \
  -H "Authorization: Bearer invalid-token"
```

**Expected Response (401 Unauthorized):**
```json
{
  "success": false,
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Invalid or expired token"
  }
}
```

---

## Testing with Makefile (Convenient Commands)

```bash
cd /home/misterfancybg/Documents/golang/go-micros-market/services/user-service

# See all available commands
make help

# Run tests
make test

# Run tests with coverage
make test-coverage

# Run specific test packages
make test-domain
make test-service
make test-handler

# Build the service
make build

# Run the service
make run

# Clean build artifacts
make clean
```

---

## Testing with Postman/Insomnia (GUI Alternative)

If you prefer a GUI:

1. **Download Postman** or **Insomnia**
2. **Import these requests:**

### Collection Structure
```
User Service
├── Health Check
│   GET http://localhost:8081/health
│
├── Auth
│   ├── Register
│   │   POST http://localhost:8081/api/v1/auth/register
│   │   Body: {"email":"...","password":"...","first_name":"...","last_name":"..."}
│   │
│   └── Login
│       POST http://localhost:8081/api/v1/auth/login
│       Body: {"email":"...","password":"..."}
│
└── User
    ├── Get Profile
    │   GET http://localhost:8081/api/v1/users/profile
    │   Header: Authorization: Bearer {{token}}
    │
    └── Update Profile
        PUT http://localhost:8081/api/v1/users/profile
        Header: Authorization: Bearer {{token}}
        Body: {"first_name":"...","last_name":"..."}
```

---

## Troubleshooting

### "Go: command not found"

Install Go:
```bash
# Download Go 1.22
wget https://go.dev/dl/go1.22.0.linux-amd64.tar.gz

# Install
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.22.0.linux-amd64.tar.gz

# Add to PATH
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.zshrc
source ~/.zshrc

# Verify
go version
```

### "Docker: permission denied"

```bash
# Add to docker group
sudo usermod -aG docker $USER
newgrp docker

# Or use sudo
sudo docker compose up -d postgres-user
```

### "Port 8081 already in use"

```bash
# Find what's using the port
lsof -i :8081

# Kill it
kill -9 <PID>

# Or change port in .env
echo "SERVER_PORT=8082" >> .env
```

### "Connection refused" to database

```bash
# Check if PostgreSQL is running
docker ps | grep postgres

# Check logs
docker logs user-service-db

# Restart container
docker restart user-service-db

# Or restart all
cd infrastructure
docker compose down
docker compose up -d postgres-user redis
```

### Tests fail with "no such table"

The repository tests use in-memory SQLite, so they should work. If they fail:

```bash
# Clean and re-download dependencies
go clean -modcache
go mod download
go mod tidy

# Run specific test
go test -v ./internal/repository/...
```

---

## Quick Start Script

Save this as `test-service.sh`:

```bash
#!/bin/bash

echo "🚀 Testing User Service"
echo ""

# Check prerequisites
echo "Checking prerequisites..."
command -v go >/dev/null 2>&1 || { echo "❌ Go not installed"; exit 1; }
command -v docker >/dev/null 2>&1 || { echo "❌ Docker not installed"; exit 1; }
echo "✅ Prerequisites OK"
echo ""

# Start infrastructure
echo "Starting infrastructure..."
cd infrastructure
docker compose up -d postgres-user redis 2>/dev/null || sudo docker compose up -d postgres-user redis
sleep 3
echo "✅ Infrastructure started"
echo ""

# Run tests
echo "Running tests..."
cd ../services/user-service
go test ./... || { echo "❌ Tests failed"; exit 1; }
echo "✅ Tests passed"
echo ""

# Start service in background
echo "Starting service..."
go run cmd/api/main.go &
SERVICE_PID=$!
sleep 3
echo "✅ Service started (PID: $SERVICE_PID)"
echo ""

# Test API
echo "Testing API..."
echo "1. Health check..."
curl -s http://localhost:8081/health | grep healthy || { echo "❌ Health check failed"; kill $SERVICE_PID; exit 1; }
echo "✅ Health check passed"

echo ""
echo "2. Register user..."
REGISTER_RESPONSE=$(curl -s -X POST http://localhost:8081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"SecurePass123!","first_name":"Test","last_name":"User"}')
echo $REGISTER_RESPONSE | grep -q '"success":true' || { echo "❌ Registration failed"; kill $SERVICE_PID; exit 1; }
echo "✅ Registration successful"

echo ""
echo "3. Login..."
LOGIN_RESPONSE=$(curl -s -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"SecurePass123!"}')
TOKEN=$(echo $LOGIN_RESPONSE | grep -o '"token":"[^"]*' | cut -d'"' -f4)
echo "✅ Login successful, token: ${TOKEN:0:20}..."

echo ""
echo "4. Get profile..."
curl -s http://localhost:8081/api/v1/users/profile \
  -H "Authorization: Bearer $TOKEN" | grep -q '"success":true' || { echo "❌ Get profile failed"; kill $SERVICE_PID; exit 1; }
echo "✅ Get profile successful"

echo ""
echo "🎉 All tests passed!"
echo ""
echo "Service is running on http://localhost:8081"
echo "To stop: kill $SERVICE_PID"
```

Make it executable and run:
```bash
chmod +x test-service.sh
./test-service.sh
```

---

## Summary

**Simplest Test (No setup):**
```bash
cd services/user-service
go test ./...
```

**Full Test (With API):**
```bash
# Terminal 1
cd infrastructure && docker compose up -d postgres-user
cd ../services/user-service && go run cmd/api/main.go

# Terminal 2
curl http://localhost:8081/health
curl -X POST http://localhost:8081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"Pass123!","first_name":"John","last_name":"Doe"}'
```

**Next Steps:**
- ✅ Tests passing? Great! Service works.
- ✅ API responding? Perfect! Ready for Phase 2.
- ❌ Issues? Check troubleshooting section above.

Happy testing! 🚀

