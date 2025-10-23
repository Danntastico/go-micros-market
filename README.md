# 🛒 Go Micros Market

A production-grade **e-commerce platform** built with **Go microservices** and **AWS**, designed for learning and AWS Developer Certification preparation.

## 🎯 Project Overview

This project implements a complete e-commerce platform using microservices architecture, covering:

- ✅ **6 Microservices**: User, Product, Order, Payment, Notification, API Gateway
- ✅ **15+ AWS Services**: ECS, RDS, DynamoDB, S3, SQS, SNS, ElastiCache, CloudWatch, and more
- ✅ **Production Patterns**: JWT auth, gRPC, event-driven architecture, caching, circuit breakers
- ✅ **Clean Architecture**: Repository pattern, dependency injection, comprehensive testing

## 📋 Quick Links

- **[Full Technical Specification](./SPEC.md)** - Complete architecture, implementation plan, and learning objectives
- **[API Documentation](./docs/api/)** - API endpoints and usage (coming soon)
- **[Deployment Guide](./docs/deployment/)** - AWS deployment instructions (coming soon)

## 🏗️ Architecture

```mermaid
graph TB
    Client[Client Apps]
    
    subgraph API["API Gateway<br/>(Rate Limiting | Auth | Routing)"]
        Gateway[API Gateway Service]
    end
    
    subgraph CoreServices["Core Microservices"]
        UserService["User Service<br/>PostgreSQL"]
        ProductService["Product Service<br/>DynamoDB"]
        OrderService["Order Service<br/>PostgreSQL"]
    end
    
    subgraph SupportServices["Support Services"]
        PaymentService["Payment Service<br/>PostgreSQL"]
        NotificationService["Notification Service<br/>SQS + SNS"]
        CacheLayer["Redis Cache<br/>ElastiCache"]
    end
    
    Client --> Gateway
    Gateway --> UserService
    Gateway --> ProductService
    Gateway --> OrderService
    
    UserService --> CacheLayer
    ProductService --> CacheLayer
    OrderService --> CacheLayer
    OrderService --> PaymentService
    OrderService --> NotificationService
    PaymentService --> NotificationService
    
    style API fill:#e1f5ff
    style CoreServices fill:#fff4e6
    style SupportServices fill:#f3e5f5
```

## 🚀 Getting Started

### Prerequisites

- **Go** 1.21+
- **Docker** & **Docker Compose**
- **AWS CLI** (for cloud deployment)
- **Make** (optional, for convenience)

### Local Development Setup

```bash
# Clone the repository
git clone https://github.com/yourusername/go-micros-market.git
cd go-micros-market

# Start infrastructure services (PostgreSQL, Redis, DynamoDB Local)
docker-compose up -d

# Run individual services (as they're built)
# Phase 1: User Service
cd services/user-service
go run cmd/main.go

# Access API
curl http://localhost:8081/health
```

## 📚 Implementation Phases

| Phase | Duration | Focus | Status |
|-------|----------|-------|--------|
| **Phase 1** | Week 1-2 | Foundation + User Service | 🔄 In Progress |
| **Phase 2** | Week 3-4 | Product & Order Services | ⏳ Pending |
| **Phase 3** | Week 5-6 | Payment & Notification Services | ⏳ Pending |
| **Phase 4** | Week 7 | API Gateway & Observability | ⏳ Pending |
| **Phase 5** | Week 8-9 | AWS Deployment | ⏳ Pending |
| **Phase 6** | Week 10 | CI/CD & Production Hardening | ⏳ Pending |

**[See full implementation plan in SPEC.md](./SPEC.md#6-implementation-phases)**

## 🛠️ Tech Stack

### Backend
- **Language**: Go 1.21+
- **Web Framework**: Chi Router
- **gRPC**: Protocol Buffers
- **ORM**: sqlx / GORM
- **Validation**: go-playground/validator

### Databases
- **PostgreSQL 15**: User, Order, Payment, Notification services
- **DynamoDB**: Product catalog
- **Redis 7**: Caching, sessions, rate limiting

### AWS Services
- **Compute**: ECS Fargate
- **Database**: RDS PostgreSQL, DynamoDB, ElastiCache
- **Storage**: S3
- **Messaging**: SQS, SNS, SES
- **Security**: IAM, Secrets Manager, KMS
- **Monitoring**: CloudWatch, X-Ray
- **DevOps**: CodePipeline, CodeBuild, CloudFormation

### DevOps
- **Containerization**: Docker
- **Orchestration**: Docker Compose (local), ECS (production)
- **CI/CD**: GitHub Actions
- **IaC**: CloudFormation
- **Monitoring**: CloudWatch, Prometheus

## 📖 Learning Objectives

### Go Programming
- ✅ Concurrency (goroutines, channels)
- ✅ Error handling patterns
- ✅ Testing strategies
- ✅ Database operations
- ✅ HTTP servers and middleware
- ✅ gRPC implementation

### Microservices Architecture
- ✅ Service decomposition
- ✅ Inter-service communication (REST/gRPC)
- ✅ Event-driven architecture
- ✅ Circuit breakers and resilience
- ✅ Distributed transactions (Saga pattern)
- ✅ API Gateway pattern

### AWS Developer Certification
- ✅ ECS/Fargate container orchestration
- ✅ RDS and DynamoDB operations
- ✅ S3 storage and pre-signed URLs
- ✅ SQS/SNS messaging patterns
- ✅ IAM security best practices
- ✅ CloudWatch monitoring and logging
- ✅ Secrets Manager and KMS
- ✅ CI/CD with AWS services

## 📁 Project Structure

```
go-micros-market/
├── services/               # Microservices
│   ├── user-service/
│   ├── product-service/
│   ├── order-service/
│   ├── payment-service/
│   ├── notification-service/
│   └── api-gateway/
├── shared/                 # Shared code
│   ├── proto/             # gRPC definitions
│   ├── pkg/               # Common packages
│   └── types/             # Shared types
├── infrastructure/         # Deployment configs
│   ├── docker-compose.yml
│   ├── cloudformation/
│   └── scripts/
├── docs/                   # Documentation
├── tests/                  # Integration & E2E tests
├── SPEC.md                 # Technical specification
└── README.md
```

## 🔐 Security Features

- ✅ JWT-based authentication
- ✅ Password hashing (bcrypt)
- ✅ Role-based access control (RBAC)
- ✅ Rate limiting
- ✅ Input validation
- ✅ SQL injection prevention
- ✅ HTTPS/TLS encryption
- ✅ AWS IAM and Secrets Manager

## 🧪 Testing

- **Unit Tests**: >80% coverage target
- **Integration Tests**: Service + database interactions
- **End-to-End Tests**: Full user flows
- **Performance Tests**: k6 load testing
- **Contract Tests**: gRPC service contracts

```bash
# Run tests
make test

# Run tests with coverage
make test-coverage

# Run integration tests
make test-integration
```

## 📊 Monitoring & Observability

- **Structured Logging**: JSON format with context
- **Metrics**: Request count, latency, error rate
- **Tracing**: AWS X-Ray (future)
- **Health Checks**: `/health` and `/health/ready` endpoints
- **Alerts**: CloudWatch alarms for critical metrics

## 🚀 Deployment

### Local
```bash
docker-compose up -d
```

### AWS (Phase 5)
```bash
# Deploy infrastructure
make deploy-infrastructure

# Deploy services
make deploy-services

# Check deployment
make verify-deployment
```

## 📝 API Documentation

API documentation will be available at `/api/v1/docs` once the services are running.

**Base URL**: `http://localhost:8080/api/v1`

**Key Endpoints**:
- `POST /users/register` - User registration
- `POST /users/login` - User authentication
- `GET /products` - List products
- `POST /orders` - Create order
- `POST /payments` - Process payment

**[See full API specification in SPEC.md](./SPEC.md#9-api-specifications)**

## 🤝 Contributing

This is a learning project, but contributions, suggestions, and feedback are welcome!

## 📄 License

MIT License - Feel free to use this project for learning purposes.

## 🎓 Resources

- [Full Technical Specification](./SPEC.md)
- [Go Documentation](https://go.dev/doc/)
- [AWS Developer Certification Guide](https://aws.amazon.com/certification/certified-developer-associate/)
- [Microservices Patterns](https://microservices.io/patterns/)

---

**Built with ❤️ for learning Go, Microservices, and AWS**
