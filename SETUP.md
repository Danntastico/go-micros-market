# Go Micros Market - Setup Guide

This guide will walk you through setting up the development environment for Go Micros Market.

## Prerequisites

### 1. Install Go 1.22+

**Linux/Ubuntu:**
```bash
# Remove old Go installation
sudo rm -rf /usr/local/go

# Download and install Go 1.22 (check for latest version)
wget https://go.dev/dl/go1.22.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.22.0.linux-amd64.tar.gz

# Add to PATH
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.zshrc
echo 'export GOPATH=$HOME/go' >> ~/.zshrc
echo 'export PATH=$PATH:$GOPATH/bin' >> ~/.zshrc
source ~/.zshrc

# Verify installation
go version
```

### 2. Install Docker & Docker Compose

**Linux/Ubuntu:**
```bash
# Install Docker
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh

# Add user to docker group
sudo usermod -aG docker $USER
newgrp docker

# Install Docker Compose
sudo curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose

# Verify installation
docker --version
docker-compose --version
```

### 3. Install Development Tools

```bash
# Install golangci-lint (for code quality)
curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin

# Install air (for live reload during development)
go install github.com/cosmtrek/air@latest
```

## Phase 1: User Service Setup

### Step 1: Navigate to Project

```bash
cd /home/misterfancybg/Documents/golang/go-micros-market
```

### Step 2: Start Infrastructure Services

```bash
# Start PostgreSQL and Redis
cd infrastructure
docker-compose up -d postgres-user redis

# Verify containers are running
docker ps

# Check PostgreSQL logs
docker logs user-service-db

# Access PostgreSQL (optional)
docker exec -it user-service-db psql -U postgres -d user_service_db
```

### Step 3: Set Up User Service

```bash
cd ../services/user-service

# Copy environment file
cp env.example .env

# Edit .env if needed (defaults should work with Docker Compose)
nano .env

# Download dependencies (if Go is installed)
go mod download

# Run tests to verify everything works
go test ./...
```

### Step 4: Run the Service

**Option A: Run Directly with Go**
```bash
# From services/user-service directory
go run cmd/api/main.go
```

**Option B: Build and Run**
```bash
go build -o user-service cmd/api/main.go
./user-service
```

**Option C: Run with Air (Live Reload)**
```bash
# Create .air.toml configuration
cat > .air.toml << 'EOF'
root = "."
testdata_dir = "testdata"
tmp_dir = "tmp"

[build]
  args_bin = []
  bin = "./tmp/main"
  cmd = "go build -o ./tmp/main ./cmd/api"
  delay = 1000
  exclude_dir = ["assets", "tmp", "vendor", "testdata"]
  exclude_file = []
  exclude_regex = ["_test.go"]
  exclude_unchanged = false
  follow_symlink = false
  full_bin = ""
  include_dir = []
  include_ext = ["go", "tpl", "tmpl", "html"]
  include_file = []
  kill_delay = "0s"
  log = "build-errors.log"
  poll = false
  poll_interval = 0
  rerun = false
  rerun_delay = 500
  send_interrupt = false
  stop_on_error = false

[color]
  app = ""
  build = "yellow"
  main = "magenta"
  runner = "green"
  watcher = "cyan"

[log]
  main_only = false
  time = false

[misc]
  clean_on_exit = false

[screen]
  clear_on_rebuild = false
  keep_scroll = true
EOF

# Run with air
air
```

### Step 5: Test the API

```bash
# Check health
curl http://localhost:8081/health

# Register a user
curl -X POST http://localhost:8081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "SecurePass123!",
    "first_name": "John",
    "last_name": "Doe"
  }'

# Login
curl -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "SecurePass123!"
  }'

# Save the token from login response
TOKEN="<paste_token_here>"

# Get profile (requires authentication)
curl http://localhost:8081/api/v1/users/profile \
  -H "Authorization: Bearer $TOKEN"
```

## Useful Commands

### Development

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/service/...

# Run linter
golangci-lint run

# Format code
go fmt ./...

# Tidy dependencies
go mod tidy
```

### Docker

```bash
# View all containers
docker ps -a

# View logs
docker logs user-service-db
docker logs microservices-redis

# Stop services
docker-compose down

# Stop and remove volumes (fresh start)
docker-compose down -v

# Rebuild and start
docker-compose up -d --build

# Access PostgreSQL
docker exec -it user-service-db psql -U postgres -d user_service_db

# Access Redis
docker exec -it microservices-redis redis-cli
```

### Database

```bash
# Connect to PostgreSQL
docker exec -it user-service-db psql -U postgres -d user_service_db

# Useful SQL commands:
\dt              # List tables
\d users         # Describe users table
SELECT * FROM users;  # Query users
\q               # Quit
```

## Troubleshooting

### Go Not Found
```bash
# Verify Go installation
which go
go version

# If not found, add to PATH
export PATH=$PATH:/usr/local/go/bin
```

### Port Already in Use
```bash
# Find process using port 8081
lsof -i :8081

# Kill the process
kill -9 <PID>

# Or change port in .env
SERVER_PORT=8082
```

### Database Connection Failed
```bash
# Check if PostgreSQL container is running
docker ps | grep postgres

# Check PostgreSQL logs
docker logs user-service-db

# Restart container
docker-compose restart postgres-user
```

### Module Errors
```bash
# Clean module cache
go clean -modcache

# Re-download dependencies
go mod download

# Verify dependencies
go mod verify
```

## Next Steps

1. ✅ Complete Phase 1: User Service
2. ⏳ Phase 2: Product Service with DynamoDB
3. ⏳ Phase 3: Order and Payment Services
4. ⏳ Phase 4: API Gateway
5. ⏳ Phase 5: AWS Deployment
6. ⏳ Phase 6: CI/CD Pipeline

## Resources

- [Go Documentation](https://go.dev/doc/)
- [GORM Documentation](https://gorm.io/docs/)
- [PostgreSQL Documentation](https://www.postgresql.org/docs/)
- [Docker Documentation](https://docs.docker.com/)
- [Project SPEC](./SPEC.md)

## Getting Help

If you encounter issues:
1. Check logs: `docker logs user-service-db`
2. Verify environment variables in `.env`
3. Ensure all containers are running: `docker ps`
4. Review error messages carefully
5. Check the README in each service directory

Happy coding! 🚀

