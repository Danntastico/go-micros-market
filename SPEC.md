# Go Micros Market - Full Technical Specification

## 📋 Table of Contents
1. [Project Overview](#project-overview)
2. [Architecture Design](#architecture-design)
3. [Microservices Breakdown](#microservices-breakdown)
4. [Technology Stack](#technology-stack)
5. [AWS Services Integration](#aws-services-integration)
6. [Implementation Phases](#implementation-phases)
7. [Key Concepts & Learning Objectives](#key-concepts--learning-objectives)
8. [Database Schemas](#database-schemas)
9. [API Specifications](#api-specifications)
10. [Security & Authentication](#security--authentication)
11. [Testing Strategy](#testing-strategy)
12. [DevOps & Deployment](#devops--deployment)

---

## 1. Project Overview

### 1.1 Description
**Go Micros Market** is a production-grade e-commerce platform built using microservices architecture in Go. This project serves as a comprehensive learning platform for:
- **Go programming** (goroutines, channels, error handling, testing)
- **Microservices architecture** (service decomposition, communication patterns)
- **AWS Developer Certification** (12+ AWS services integration)
- **DevOps practices** (Docker, CI/CD, monitoring)

### 1.2 Business Requirements
- Users can register, login, and manage profiles
- Browse and search product catalog
- Add products to cart
- Place and track orders
- Process payments (mock Stripe integration)
- Receive order notifications via email/SMS
- Admin panel for product/order management

### 1.3 Non-Functional Requirements
- **Scalability**: Handle 10,000+ concurrent users
- **Availability**: 99.9% uptime (three nines)
- **Performance**: API response time < 200ms (95th percentile)
- **Security**: JWT-based auth, encrypted passwords, secure API communication
- **Observability**: Comprehensive logging, metrics, and tracing

---

## 2. Architecture Design

### 2.1 High-Level Architecture

```mermaid
graph TB
    Client[Client Apps]
    
    subgraph API["API Gateway<br/>(Go + Chi Router)<br/>Rate Limiting | Auth | Routing | CORS"]
        Gateway[API Gateway Service]
    end
    
    subgraph CoreServices["Core Microservices"]
        UserService["User Service<br/>(REST/gRPC)<br/>PostgreSQL"]
        ProductService["Product Service<br/>(REST/gRPC)<br/>DynamoDB"]
        OrderService["Order Service<br/>(REST/gRPC)<br/>PostgreSQL"]
    end
    
    subgraph SupportServices["Support Services"]
        PaymentService["Payment Service<br/>(REST/gRPC)<br/>PostgreSQL"]
        NotificationService["Notification Service<br/>(SQS Consumer)<br/>Event-Driven"]
        CacheLayer["Cache Layer<br/>(Redis/AWS)<br/>ElastiCache"]
    end
    
    subgraph Messaging["Async Messaging"]
        SQS["AWS SQS<br/>(Message Queue)"]
    end
    
    Client --> Gateway
    Gateway --> UserService
    Gateway --> ProductService
    Gateway --> OrderService
    
    UserService --> CacheLayer
    ProductService --> CacheLayer
    OrderService --> CacheLayer
    
    OrderService --> PaymentService
    PaymentService --> SQS
    OrderService --> SQS
    SQS --> NotificationService
    
    style API fill:#e1f5ff
    style CoreServices fill:#fff4e6
    style SupportServices fill:#f3e5f5
    style Messaging fill:#e8f5e9
```

### 2.2 Communication Patterns

**Synchronous Communication:**
- **Client → API Gateway**: REST (HTTP/JSON)
- **API Gateway → Services**: REST/gRPC
- **Service → Service**: gRPC (inter-service calls)

**Asynchronous Communication:**
- **Order Service → Notification Service**: AWS SQS
- **Payment Service → Notification Service**: AWS SQS
- **Event Publishing**: AWS SNS for pub/sub patterns

### 2.3 Data Flow Examples

**User Registration Flow:**
```mermaid
sequenceDiagram
    participant Client
    participant APIGateway as API Gateway
    participant UserService as User Service
    participant PostgreSQL
    participant SQS as AWS SQS
    participant NotificationService as Notification Service
    participant SNS as AWS SNS

    Client->>APIGateway: POST /api/v1/users/register
    APIGateway->>UserService: gRPC CreateUser()
    UserService->>PostgreSQL: Insert user record
    PostgreSQL-->>UserService: Success
    UserService->>SQS: Publish "user.registered" event
    UserService-->>APIGateway: User created
    APIGateway-->>Client: 201 Created
    
    SQS->>NotificationService: Consume event
    NotificationService->>SNS: Send welcome email
    SNS-->>NotificationService: Email sent
```

**Order Placement Flow:**
```mermaid
sequenceDiagram
    participant Client
    participant APIGateway as API Gateway
    participant OrderService as Order Service
    participant ProductService as Product Service
    participant PaymentService as Payment Service
    participant PostgreSQL
    participant SQS as AWS SQS
    participant NotificationService as Notification Service

    Client->>APIGateway: POST /api/v1/orders
    APIGateway->>OrderService: gRPC CreateOrder()
    
    OrderService->>ProductService: gRPC CheckInventory()
    ProductService-->>OrderService: Inventory available
    
    OrderService->>PaymentService: gRPC ProcessPayment()
    PaymentService-->>OrderService: Payment successful
    
    OrderService->>PostgreSQL: Insert order
    PostgreSQL-->>OrderService: Order saved
    
    OrderService->>SQS: Publish "order.created" event
    OrderService-->>APIGateway: Order created
    APIGateway-->>Client: 201 Created
    
    SQS->>NotificationService: Consume event
    NotificationService->>Client: Send order confirmation email
    
    SQS->>ProductService: Consume event
    ProductService->>ProductService: Update inventory
```

---

## 3. Microservices Breakdown

### 3.1 User Service

**Responsibilities:**
- User registration and authentication
- Profile management (CRUD operations)
- Password reset and email verification
- JWT token generation and validation
- Role-based access control (RBAC)

**Tech Stack:**
- **Database**: PostgreSQL (RDS in production)
- **Cache**: Redis for session/token blacklisting
- **Framework**: Chi router + custom handlers
- **Authentication**: JWT (HS256/RS256)

**Endpoints:**
```
POST   /api/v1/users/register        - Create new user
POST   /api/v1/users/login           - Authenticate user
POST   /api/v1/users/logout          - Invalidate token
GET    /api/v1/users/profile         - Get user profile
PUT    /api/v1/users/profile         - Update profile
POST   /api/v1/users/reset-password  - Reset password
GET    /api/v1/users/:id             - Get user by ID (admin)
```

**gRPC Services:**
```protobuf
service UserService {
  rpc CreateUser(CreateUserRequest) returns (UserResponse);
  rpc GetUser(GetUserRequest) returns (UserResponse);
  rpc ValidateToken(ValidateTokenRequest) returns (ValidateTokenResponse);
  rpc UpdateUser(UpdateUserRequest) returns (UserResponse);
}
```

**Learning Concepts:**
- ✅ Go struct tags and validation
- ✅ Password hashing (bcrypt)
- ✅ JWT implementation
- ✅ Database migrations (golang-migrate)
- ✅ Repository pattern
- ✅ Error handling best practices
- ✅ Middleware (logging, auth, CORS)

---

### 3.2 Product Service

**Responsibilities:**
- Product catalog management
- Inventory tracking
- Product search and filtering
- Category management
- Image upload to S3

**Tech Stack:**
- **Database**: DynamoDB (scalable, NoSQL)
- **Cache**: Redis for popular products
- **Storage**: S3 for product images
- **Search**: Basic filtering (future: ElasticSearch)

**Endpoints:**
```
GET    /api/v1/products              - List products (paginated)
GET    /api/v1/products/:id          - Get product details
POST   /api/v1/products              - Create product (admin)
PUT    /api/v1/products/:id          - Update product (admin)
DELETE /api/v1/products/:id          - Delete product (admin)
GET    /api/v1/products/search       - Search products
POST   /api/v1/products/:id/images   - Upload product image
GET    /api/v1/categories            - List categories
```

**DynamoDB Schema:**
```
Table: products
PK: product_id (String)
SK: created_at (Number)

Attributes:
- name (String)
- description (String)
- price (Number)
- category_id (String)
- inventory_count (Number)
- image_urls (List)
- is_active (Boolean)
- metadata (Map)

GSI1: category_id-price-index
GSI2: name-index (for search)
```

**Learning Concepts:**
- ✅ DynamoDB single-table design
- ✅ Global Secondary Indexes (GSI)
- ✅ AWS SDK for Go (v2)
- ✅ S3 pre-signed URLs for uploads
- ✅ Pagination strategies
- ✅ Caching with Redis
- ✅ Image handling and validation

---

### 3.3 Order Service

**Responsibilities:**
- Order creation and management
- Order status tracking
- Order history and details
- Integration with Payment Service
- Inventory reservation

**Tech Stack:**
- **Database**: PostgreSQL with transactions
- **Cache**: Redis for active orders
- **Queue**: SQS for async processing

**Endpoints:**
```
POST   /api/v1/orders                - Create new order
GET    /api/v1/orders                - List user orders
GET    /api/v1/orders/:id            - Get order details
PUT    /api/v1/orders/:id/cancel     - Cancel order
GET    /api/v1/orders/:id/status     - Track order status
```

**Database Schema:**
```sql
CREATE TABLE orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    status VARCHAR(50) NOT NULL,
    total_amount DECIMAL(10, 2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'USD',
    shipping_address JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE order_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID REFERENCES orders(id),
    product_id UUID NOT NULL,
    quantity INTEGER NOT NULL,
    price DECIMAL(10, 2) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_orders_user_id ON orders(user_id);
CREATE INDEX idx_orders_status ON orders(status);
```

**Learning Concepts:**
- ✅ Database transactions (ACID)
- ✅ Saga pattern (distributed transactions)
- ✅ State machines for order status
- ✅ Idempotency keys
- ✅ gRPC client implementation
- ✅ Event-driven architecture
- ✅ JSONB in PostgreSQL

---

### 3.4 Payment Service

**Responsibilities:**
- Payment processing (mock Stripe)
- Payment method management
- Transaction history
- Refund processing
- Payment webhooks

**Tech Stack:**
- **Database**: PostgreSQL
- **External**: Stripe API (mock mode)
- **Security**: PCI-DSS considerations (no card storage)

**Endpoints:**
```
POST   /api/v1/payments              - Process payment
GET    /api/v1/payments/:id          - Get payment status
POST   /api/v1/payments/:id/refund   - Refund payment
GET    /api/v1/payments/methods      - List payment methods
POST   /api/v1/payments/webhooks     - Stripe webhooks
```

**Database Schema:**
```sql
CREATE TABLE payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL,
    user_id UUID NOT NULL,
    amount DECIMAL(10, 2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'USD',
    status VARCHAR(50) NOT NULL,
    payment_method VARCHAR(50),
    stripe_payment_id VARCHAR(255),
    metadata JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_payments_order_id ON payments(order_id);
CREATE INDEX idx_payments_user_id ON payments(user_id);
```

**Learning Concepts:**
- ✅ External API integration
- ✅ Webhook handling
- ✅ Idempotency in payments
- ✅ Error recovery strategies
- ✅ Secrets management (AWS Secrets Manager)
- ✅ Retry mechanisms with exponential backoff

---

### 3.5 Notification Service

**Responsibilities:**
- Send email notifications
- Send SMS notifications (optional)
- Event consumption from SQS
- Template management
- Notification history

**Tech Stack:**
- **Queue**: AWS SQS (consumer)
- **Email**: AWS SES
- **SMS**: AWS SNS (optional)
- **Database**: PostgreSQL for notification logs

**Event Types:**
```
- user.registered       → Welcome email
- order.created         → Order confirmation
- order.shipped         → Shipping notification
- payment.successful    → Payment receipt
- payment.failed        → Payment failure alert
```

**Learning Concepts:**
- ✅ SQS long polling
- ✅ Message deduplication
- ✅ Dead letter queues (DLQ)
- ✅ AWS SES integration
- ✅ Goroutines for concurrent processing
- ✅ Graceful shutdown
- ✅ Template rendering (html/template)

---

### 3.6 API Gateway

**Responsibilities:**
- Single entry point for all clients
- Request routing to microservices
- Authentication validation
- Rate limiting
- CORS handling
- Request/response logging
- Circuit breaker pattern

**Tech Stack:**
- **Framework**: Chi router
- **Rate Limiting**: Redis-based
- **Circuit Breaker**: gobreaker library
- **Proxy**: Custom reverse proxy

**Features:**
```
✅ JWT validation (via User Service)
✅ Rate limiting (100 req/min per user)
✅ Request timeout (30s)
✅ CORS configuration
✅ Request/response logging
✅ Error standardization
✅ API versioning (/api/v1)
✅ Health checks (/health)
```

**Learning Concepts:**
- ✅ Reverse proxy implementation
- ✅ Middleware chaining
- ✅ Circuit breaker pattern
- ✅ Rate limiting algorithms (token bucket)
- ✅ Context propagation
- ✅ Distributed tracing (future: X-Ray)

---

## 4. Technology Stack

### 4.1 Backend
- **Language**: Go 1.21+
- **Web Framework**: Chi (lightweight, idiomatic)
- **gRPC**: Protocol Buffers + gRPC-Go
- **Validation**: go-playground/validator
- **ORM**: sqlx (lightweight) / GORM (optional)
- **Migration**: golang-migrate
- **Testing**: Go testing + testify

### 4.2 Databases
- **PostgreSQL 15**: User, Order, Payment services
- **DynamoDB**: Product catalog
- **Redis 7**: Caching, sessions, rate limiting

### 4.3 Message Queue
- **AWS SQS**: Asynchronous messaging
- **AWS SNS**: Pub/Sub notifications

### 4.4 Infrastructure
- **Docker**: Containerization
- **Docker Compose**: Local development
- **AWS ECS/Fargate**: Container orchestration
- **AWS RDS**: Managed PostgreSQL
- **AWS ElastiCache**: Managed Redis
- **AWS S3**: Object storage
- **AWS CloudWatch**: Logging & monitoring
- **AWS Secrets Manager**: Secrets management
- **AWS CloudFormation**: Infrastructure as Code

### 4.5 Development Tools
- **Air**: Live reload for Go development
- **golangci-lint**: Linting
- **Postman/Insomnia**: API testing
- **pgAdmin**: PostgreSQL GUI
- **DynamoDB Local**: Local DynamoDB testing

---

## 5. AWS Services Integration

### 5.1 Service Mapping

| Microservice | AWS Compute | AWS Database | AWS Storage | AWS Messaging |
|--------------|-------------|--------------|-------------|---------------|
| User Service | ECS Fargate | RDS PostgreSQL | - | - |
| Product Service | ECS Fargate | DynamoDB | S3 | - |
| Order Service | ECS Fargate | RDS PostgreSQL | - | SQS |
| Payment Service | ECS Fargate | RDS PostgreSQL | - | SQS |
| Notification Service | ECS Fargate | RDS PostgreSQL | - | SQS, SNS, SES |
| API Gateway | ECS Fargate | ElastiCache Redis | - | - |

### 5.2 AWS Developer Certification Coverage

**Core Services (Must Know):**
- ✅ **EC2/ECS**: Container hosting
- ✅ **RDS**: Managed databases
- ✅ **DynamoDB**: NoSQL operations, indexes, queries
- ✅ **S3**: Object storage, pre-signed URLs, versioning
- ✅ **SQS**: Message queuing, long polling, DLQ
- ✅ **SNS**: Pub/Sub, email/SMS notifications
- ✅ **Lambda**: Event-driven functions (future phase)
- ✅ **API Gateway**: REST APIs (alternative to custom gateway)
- ✅ **CloudWatch**: Logs, metrics, alarms
- ✅ **IAM**: Roles, policies, permissions

**Security & Compliance:**
- ✅ **Secrets Manager**: Database credentials, API keys
- ✅ **KMS**: Encryption keys
- ✅ **WAF**: Web application firewall (future)
- ✅ **Cognito**: User authentication (alternative to custom JWT)

**Developer Tools:**
- ✅ **CodePipeline**: CI/CD pipelines
- ✅ **CodeBuild**: Build automation
- ✅ **CodeDeploy**: Blue/green deployments
- ✅ **CloudFormation**: Infrastructure as Code
- ✅ **X-Ray**: Distributed tracing (future)

### 5.3 Cost Optimization
- Free tier usage for learning
- Local development with LocalStack/DynamoDB Local
- ECS Fargate Spot instances
- S3 lifecycle policies
- RDS reserved instances (production)

---

## 6. Implementation Phases

### Phase 1: Foundation (Week 1-2)
**Goal**: Set up project structure and build User Service

**Tasks:**
- [x] Initialize monorepo structure
- [ ] Set up Docker & Docker Compose
- [ ] Create User Service
  - [ ] PostgreSQL setup with migrations
  - [ ] User registration endpoint
  - [ ] Login with JWT
  - [ ] Profile management
- [ ] Write unit tests (>80% coverage)
- [ ] Add logging and error handling
- [ ] Create Postman collection

**Deliverables:**
- Working User Service with REST API
- Docker Compose for local development
- Basic CI/CD pipeline (GitHub Actions)

**Learning Outcomes:**
- Go project structure
- Database migrations
- JWT authentication
- Testing in Go
- Docker basics

---

### Phase 2: Core Services (Week 3-4)
**Goal**: Build Product and Order services

**Tasks:**
- [ ] Create Product Service
  - [ ] DynamoDB table design
  - [ ] CRUD operations
  - [ ] S3 image upload
  - [ ] Redis caching
- [ ] Create Order Service
  - [ ] PostgreSQL schema
  - [ ] Order creation flow
  - [ ] Integration with Product Service (gRPC)
  - [ ] Transaction handling
- [ ] Add gRPC communication between services
- [ ] Implement service discovery (local)

**Deliverables:**
- Product Service with DynamoDB + S3
- Order Service with PostgreSQL
- gRPC inter-service communication
- Integration tests

**Learning Outcomes:**
- DynamoDB operations (PutItem, Query, Scan)
- S3 SDK usage
- gRPC implementation
- Distributed transactions (Saga pattern)
- Redis caching strategies

---

### Phase 3: Payments & Events (Week 5-6)
**Goal**: Add Payment and Notification services

**Tasks:**
- [ ] Create Payment Service
  - [ ] Mock Stripe integration
  - [ ] Payment processing logic
  - [ ] Webhook handling
  - [ ] Refund support
- [ ] Create Notification Service
  - [ ] SQS consumer
  - [ ] Email templates
  - [ ] AWS SES integration
  - [ ] Event handling
- [ ] Implement async messaging with SQS
- [ ] Add event publishing to Order Service

**Deliverables:**
- Payment Service with Stripe mock
- Notification Service with SQS/SES
- Event-driven architecture

**Learning Outcomes:**
- SQS message consumption
- SNS pub/sub patterns
- AWS SES email sending
- Webhook security (signature validation)
- Goroutines for concurrent processing

---

### Phase 4: API Gateway & Observability (Week 7)
**Goal**: Build API Gateway and add monitoring

**Tasks:**
- [ ] Create API Gateway
  - [ ] Request routing
  - [ ] JWT validation middleware
  - [ ] Rate limiting with Redis
  - [ ] Circuit breaker
  - [ ] CORS handling
- [ ] Add structured logging (logrus/zap)
- [ ] Implement health checks
- [ ] Add metrics collection (Prometheus format)
- [ ] Create monitoring dashboards

**Deliverables:**
- API Gateway with all features
- Centralized logging
- Health check endpoints
- Metrics exporters

**Learning Outcomes:**
- Middleware patterns
- Circuit breaker implementation
- Rate limiting algorithms
- Observability best practices
- Context propagation

---

### Phase 5: AWS Deployment (Week 8-9)
**Goal**: Deploy to AWS and integrate cloud services

**Tasks:**
- [ ] Set up AWS infrastructure
  - [ ] VPC and networking
  - [ ] RDS PostgreSQL instances
  - [ ] DynamoDB tables
  - [ ] ElastiCache Redis cluster
  - [ ] S3 buckets
  - [ ] SQS queues and SNS topics
- [ ] Create ECR repositories
- [ ] Build Docker images
- [ ] Deploy to ECS Fargate
- [ ] Configure Application Load Balancer
- [ ] Set up CloudWatch logging
- [ ] Configure Secrets Manager
- [ ] Implement IAM roles and policies

**Deliverables:**
- Full AWS deployment
- CloudFormation templates
- Deployment documentation

**Learning Outcomes:**
- AWS ECS/Fargate orchestration
- VPC and security groups
- IAM best practices
- CloudFormation/IaC
- Production deployment strategies

---

### Phase 6: CI/CD & Production Readiness (Week 10)
**Goal**: Automate deployments and production hardening

**Tasks:**
- [ ] Set up GitHub Actions pipeline
  - [ ] Automated testing
  - [ ] Linting and formatting
  - [ ] Docker image building
  - [ ] ECS deployment
- [ ] Add integration tests
- [ ] Implement blue/green deployment
- [ ] Set up CloudWatch alarms
- [ ] Add distributed tracing (AWS X-Ray)
- [ ] Security scanning (Trivy, gosec)
- [ ] Performance testing (k6)

**Deliverables:**
- Full CI/CD pipeline
- Production-ready application
- Monitoring and alerting
- Security hardening

**Learning Outcomes:**
- CI/CD best practices
- Blue/green deployments
- AWS X-Ray tracing
- Security scanning
- Performance testing

---

## 7. Key Concepts & Learning Objectives

### 7.1 Go Programming Concepts

**Fundamentals:**
- ✅ Package organization and imports
- ✅ Structs, interfaces, and embedding
- ✅ Error handling patterns (error wrapping, custom errors)
- ✅ Pointers vs values
- ✅ Slices, maps, and arrays

**Concurrency:**
- ✅ Goroutines and the go keyword
- ✅ Channels (buffered/unbuffered)
- ✅ Select statements
- ✅ Mutexes and sync primitives
- ✅ Context package for cancellation
- ✅ Worker pools

**Web Development:**
- ✅ HTTP handlers and middleware
- ✅ JSON encoding/decoding
- ✅ Request validation
- ✅ Chi router patterns
- ✅ HTTP client best practices

**Database:**
- ✅ database/sql interface
- ✅ Query parameterization (SQL injection prevention)
- ✅ Connection pooling
- ✅ Transactions and rollbacks
- ✅ Migration strategies

**Testing:**
- ✅ Table-driven tests
- ✅ Mocking with interfaces
- ✅ Test fixtures and helpers
- ✅ Integration testing
- ✅ Benchmark tests

---

### 7.2 Microservices Concepts

**Architecture Patterns:**
- ✅ Service decomposition strategies
- ✅ Database per service pattern
- ✅ API Gateway pattern
- ✅ Saga pattern (distributed transactions)
- ✅ Event sourcing (future)
- ✅ CQRS (Command Query Responsibility Segregation)

**Communication:**
- ✅ Synchronous vs asynchronous
- ✅ REST API design (RESTful principles)
- ✅ gRPC for inter-service communication
- ✅ Message queues (SQS)
- ✅ Event-driven architecture

**Resilience:**
- ✅ Circuit breaker pattern
- ✅ Retry with exponential backoff
- ✅ Timeout handling
- ✅ Graceful degradation
- ✅ Health checks and readiness probes

**Data Management:**
- ✅ Eventual consistency
- ✅ Data duplication strategies
- ✅ Caching patterns (cache-aside, write-through)
- ✅ Database transaction boundaries

---

### 7.3 AWS Developer Certification Concepts

**Compute:**
- ✅ ECS task definitions and services
- ✅ Fargate vs EC2 launch types
- ✅ Container orchestration
- ✅ Auto-scaling policies

**Database:**
- ✅ RDS multi-AZ deployments
- ✅ Read replicas
- ✅ DynamoDB capacity modes (on-demand vs provisioned)
- ✅ DynamoDB indexes (LSI, GSI)
- ✅ DynamoDB streams
- ✅ ElastiCache strategies

**Storage:**
- ✅ S3 storage classes
- ✅ S3 lifecycle policies
- ✅ Pre-signed URLs
- ✅ S3 event notifications
- ✅ Versioning and encryption

**Messaging:**
- ✅ SQS standard vs FIFO queues
- ✅ SQS long polling
- ✅ Dead letter queues
- ✅ SNS topics and subscriptions
- ✅ SNS/SQS fanout pattern

**Security:**
- ✅ IAM roles and policies
- ✅ Least privilege principle
- ✅ Secrets Manager rotation
- ✅ KMS encryption
- ✅ VPC security groups
- ✅ Network ACLs

**Monitoring:**
- ✅ CloudWatch Logs and metrics
- ✅ CloudWatch Alarms
- ✅ X-Ray tracing
- ✅ Custom metrics
- ✅ Log aggregation

**DevOps:**
- ✅ CodePipeline stages
- ✅ CodeBuild buildspec
- ✅ CodeDeploy strategies
- ✅ CloudFormation stacks
- ✅ Parameter Store vs Secrets Manager

---

### 7.4 Best Practices

**Code Quality:**
- ✅ SOLID principles
- ✅ Clean architecture (Domain, Use Cases, Interface Adapters)
- ✅ Repository pattern
- ✅ Dependency injection
- ✅ Error handling conventions
- ✅ Code linting and formatting

**Security:**
- ✅ JWT best practices
- ✅ Password hashing (bcrypt, cost factor)
- ✅ Input validation and sanitization
- ✅ SQL injection prevention
- ✅ XSS protection
- ✅ CORS configuration
- ✅ Rate limiting
- ✅ API key rotation

**Performance:**
- ✅ Database indexing strategies
- ✅ Connection pooling
- ✅ Caching strategies
- ✅ Query optimization
- ✅ Lazy loading vs eager loading
- ✅ Pagination techniques

**Observability:**
- ✅ Structured logging
- ✅ Log levels and context
- ✅ Request tracing
- ✅ Metrics collection
- ✅ Error tracking
- ✅ Performance monitoring

---

## 8. Database Schemas

### 8.1 User Service (PostgreSQL)

```sql
-- Users table
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    phone VARCHAR(20),
    role VARCHAR(20) DEFAULT 'customer',
    is_verified BOOLEAN DEFAULT FALSE,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Addresses table
CREATE TABLE addresses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    address_line1 VARCHAR(255) NOT NULL,
    address_line2 VARCHAR(255),
    city VARCHAR(100) NOT NULL,
    state VARCHAR(100),
    postal_code VARCHAR(20) NOT NULL,
    country VARCHAR(100) NOT NULL,
    is_default BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Refresh tokens (for JWT)
CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    token VARCHAR(500) NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_addresses_user_id ON addresses(user_id);
CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_token ON refresh_tokens(token);
```

### 8.2 Product Service (DynamoDB)

```
Table: products
Partition Key: product_id (String)
Sort Key: N/A

Attributes:
{
  "product_id": "prod_123456",
  "name": "Wireless Headphones",
  "description": "High-quality wireless headphones...",
  "price": 129.99,
  "currency": "USD",
  "category_id": "cat_electronics",
  "category_name": "Electronics",
  "inventory_count": 50,
  "image_urls": ["https://s3.../image1.jpg"],
  "specifications": {
    "brand": "TechBrand",
    "model": "WH-1000",
    "color": "Black"
  },
  "is_active": true,
  "created_at": 1698012345,
  "updated_at": 1698012345
}

GSI1: category_id-price-index
  Partition Key: category_id
  Sort Key: price
  Use case: Get products by category sorted by price

GSI2: created_at-index
  Partition Key: is_active
  Sort Key: created_at
  Use case: Get latest products
```

```
Table: categories
Partition Key: category_id (String)

Attributes:
{
  "category_id": "cat_electronics",
  "name": "Electronics",
  "description": "Electronic devices and accessories",
  "parent_category_id": null,
  "is_active": true,
  "created_at": 1698012345
}
```

### 8.3 Order Service (PostgreSQL)

```sql
-- Orders table
CREATE TABLE orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    subtotal DECIMAL(10, 2) NOT NULL,
    tax DECIMAL(10, 2) DEFAULT 0,
    shipping_cost DECIMAL(10, 2) DEFAULT 0,
    total_amount DECIMAL(10, 2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'USD',
    shipping_address JSONB NOT NULL,
    billing_address JSONB,
    notes TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Order items
CREATE TABLE order_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID REFERENCES orders(id) ON DELETE CASCADE,
    product_id UUID NOT NULL,
    product_name VARCHAR(255) NOT NULL,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    unit_price DECIMAL(10, 2) NOT NULL,
    total_price DECIMAL(10, 2) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Order status history
CREATE TABLE order_status_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID REFERENCES orders(id) ON DELETE CASCADE,
    from_status VARCHAR(50),
    to_status VARCHAR(50) NOT NULL,
    notes TEXT,
    changed_by UUID,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_orders_user_id ON orders(user_id);
CREATE INDEX idx_orders_status ON orders(status);
CREATE INDEX idx_orders_created_at ON orders(created_at DESC);
CREATE INDEX idx_order_items_order_id ON order_items(order_id);
CREATE INDEX idx_order_status_history_order_id ON order_status_history(order_id);

-- Order statuses: pending, confirmed, processing, shipped, delivered, cancelled, refunded
```

### 8.4 Payment Service (PostgreSQL)

```sql
-- Payments table
CREATE TABLE payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL,
    user_id UUID NOT NULL,
    amount DECIMAL(10, 2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'USD',
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    payment_method VARCHAR(50) NOT NULL,
    stripe_payment_intent_id VARCHAR(255),
    stripe_charge_id VARCHAR(255),
    error_message TEXT,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Refunds table
CREATE TABLE refunds (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payment_id UUID REFERENCES payments(id) ON DELETE CASCADE,
    amount DECIMAL(10, 2) NOT NULL,
    reason VARCHAR(255),
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    stripe_refund_id VARCHAR(255),
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_payments_order_id ON payments(order_id);
CREATE INDEX idx_payments_user_id ON payments(user_id);
CREATE INDEX idx_payments_status ON payments(status);
CREATE INDEX idx_refunds_payment_id ON refunds(payment_id);

-- Payment statuses: pending, processing, succeeded, failed, cancelled
-- Refund statuses: pending, succeeded, failed
```

### 8.5 Notification Service (PostgreSQL)

```sql
-- Notifications table
CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    type VARCHAR(50) NOT NULL,
    channel VARCHAR(20) NOT NULL,
    recipient VARCHAR(255) NOT NULL,
    subject VARCHAR(255),
    body TEXT NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    error_message TEXT,
    metadata JSONB,
    sent_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Notification templates
CREATE TABLE notification_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) UNIQUE NOT NULL,
    type VARCHAR(50) NOT NULL,
    channel VARCHAR(20) NOT NULL,
    subject_template TEXT,
    body_template TEXT NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_notifications_user_id ON notifications(user_id);
CREATE INDEX idx_notifications_status ON notifications(status);
CREATE INDEX idx_notifications_created_at ON notifications(created_at DESC);

-- Types: user_registered, order_created, order_shipped, payment_success, payment_failed
-- Channels: email, sms, push
-- Statuses: pending, sent, failed, bounced
```

---

## 9. API Specifications

### 9.1 REST API Standards

**Base URL:**
```
Development: http://localhost:8080/api/v1
Production: https://api.gomicrosmarket.com/api/v1
```

**HTTP Status Codes:**
- `200 OK`: Successful GET, PUT, PATCH
- `201 Created`: Successful POST
- `204 No Content`: Successful DELETE
- `400 Bad Request`: Validation errors
- `401 Unauthorized`: Missing/invalid token
- `403 Forbidden`: Insufficient permissions
- `404 Not Found`: Resource not found
- `409 Conflict`: Duplicate resource
- `422 Unprocessable Entity`: Business logic error
- `429 Too Many Requests`: Rate limit exceeded
- `500 Internal Server Error`: Server error
- `503 Service Unavailable`: Service down

**Error Response Format:**
```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid request parameters",
    "details": [
      {
        "field": "email",
        "message": "Invalid email format"
      }
    ],
    "request_id": "req_123456"
  }
}
```

**Success Response Format:**
```json
{
  "data": { ... },
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 100,
    "total_pages": 5
  }
}
```

**Authentication:**
```
Header: Authorization: Bearer <JWT_TOKEN>
```

**Pagination:**
```
Query params: ?page=1&per_page=20&sort_by=created_at&order=desc
```

### 9.2 API Endpoints Summary

**User Service:**
```
POST   /api/v1/users/register
POST   /api/v1/users/login
POST   /api/v1/users/logout
GET    /api/v1/users/profile
PUT    /api/v1/users/profile
POST   /api/v1/users/reset-password
GET    /api/v1/users/:id (admin)
GET    /api/v1/users/addresses
POST   /api/v1/users/addresses
PUT    /api/v1/users/addresses/:id
DELETE /api/v1/users/addresses/:id
```

**Product Service:**
```
GET    /api/v1/products
GET    /api/v1/products/:id
POST   /api/v1/products (admin)
PUT    /api/v1/products/:id (admin)
DELETE /api/v1/products/:id (admin)
GET    /api/v1/products/search?q=headphones
GET    /api/v1/products/category/:category_id
POST   /api/v1/products/:id/images (admin)
GET    /api/v1/categories
POST   /api/v1/categories (admin)
```

**Order Service:**
```
POST   /api/v1/orders
GET    /api/v1/orders
GET    /api/v1/orders/:id
PUT    /api/v1/orders/:id/cancel
GET    /api/v1/orders/:id/status
```

**Payment Service:**
```
POST   /api/v1/payments
GET    /api/v1/payments/:id
POST   /api/v1/payments/:id/refund (admin)
POST   /api/v1/payments/webhooks (Stripe)
```

**Health & Monitoring:**
```
GET    /health
GET    /health/ready
GET    /metrics (Prometheus)
```

---

## 10. Security & Authentication

### 10.1 JWT Authentication

**Token Structure:**
```json
{
  "header": {
    "alg": "HS256",
    "typ": "JWT"
  },
  "payload": {
    "sub": "user_id_123",
    "email": "user@example.com",
    "role": "customer",
    "exp": 1698099999,
    "iat": 1698012345
  }
}
```

**Token Types:**
- **Access Token**: Short-lived (15 minutes), used for API requests
- **Refresh Token**: Long-lived (7 days), used to get new access tokens

**Security Measures:**
- ✅ HTTPS only (TLS 1.2+)
- ✅ Token expiration
- ✅ Refresh token rotation
- ✅ Token blacklisting (Redis)
- ✅ Secure password hashing (bcrypt, cost 12)
- ✅ Rate limiting on auth endpoints
- ✅ Account lockout after failed attempts

### 10.2 Password Requirements
- Minimum 8 characters
- At least one uppercase letter
- At least one lowercase letter
- At least one number
- At least one special character

### 10.3 API Security
- ✅ Input validation (all endpoints)
- ✅ SQL injection prevention (parameterized queries)
- ✅ XSS protection (output encoding)
- ✅ CSRF protection (not applicable for API-only)
- ✅ CORS configuration (whitelist origins)
- ✅ Request size limits (10MB)
- ✅ Rate limiting (100 req/min per user)

### 10.4 AWS Security
- ✅ IAM roles (no hardcoded credentials)
- ✅ Secrets Manager for sensitive data
- ✅ KMS encryption for data at rest
- ✅ VPC with private subnets
- ✅ Security groups (least privilege)
- ✅ CloudWatch for security monitoring
- ✅ AWS WAF (future)

---

## 11. Testing Strategy

### 11.1 Unit Tests
- **Coverage Target**: >80%
- **Framework**: Go testing + testify
- **Scope**: Individual functions, methods
- **Mocking**: Interface-based mocking

**Example:**
```go
func TestCreateUser(t *testing.T) {
    tests := []struct {
        name    string
        input   CreateUserRequest
        want    *User
        wantErr bool
    }{
        // Test cases...
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Test implementation
        })
    }
}
```

### 11.2 Integration Tests
- **Scope**: Service + database interactions
- **Tools**: Testcontainers for PostgreSQL/Redis
- **Focus**: API endpoints, database operations

### 11.3 End-to-End Tests
- **Scope**: Full user flows across services
- **Tools**: Go testing + HTTP client
- **Scenarios**: Register → Login → Browse → Order → Payment

### 11.4 Performance Tests
- **Tool**: k6 (load testing)
- **Metrics**: Throughput, latency, error rate
- **Target**: 1000 RPS, p95 < 200ms

---

## 12. DevOps & Deployment

### 12.1 Local Development

**Prerequisites:**
```bash
- Go 1.21+
- Docker & Docker Compose
- PostgreSQL 15 (via Docker)
- Redis 7 (via Docker)
- AWS CLI (for AWS local testing)
```

**Setup:**
```bash
git clone https://github.com/yourusername/go-micros-market.git
cd go-micros-market
docker-compose up -d
make run-user-service
```

### 12.2 Docker Setup

**Each service has:**
- Multi-stage Dockerfile (build + runtime)
- Minimal Alpine-based images
- Non-root user
- Health checks
- .dockerignore for optimization

**Docker Compose Services:**
```yaml
services:
  - postgres (User, Order, Payment DBs)
  - redis (Cache, sessions)
  - dynamodb-local (Product service)
  - user-service
  - product-service
  - order-service
  - payment-service
  - notification-service
  - api-gateway
```

### 12.3 CI/CD Pipeline (GitHub Actions)

**Stages:**
1. **Lint & Format**: golangci-lint, gofmt
2. **Test**: Unit tests with coverage
3. **Build**: Docker images
4. **Push**: ECR registry
5. **Deploy**: ECS Fargate update
6. **Verify**: Health check validation

**Branches:**
- `main`: Auto-deploy to production
- `develop`: Auto-deploy to staging
- `feature/*`: Run tests only

### 12.4 AWS Deployment Architecture

```mermaid
graph TB
    subgraph Internet["Public Internet"]
        Users[Users/Clients]
    end
    
    subgraph PublicSubnet["Public Subnet"]
        ALB["Application Load Balancer<br/>(AWS ALB)"]
    end
    
    subgraph PrivateSubnet["Private Subnet - Application Tier"]
        APIGateway1["API Gateway<br/>ECS Fargate Task"]
        APIGateway2["API Gateway<br/>ECS Fargate Task"]
        
        UserService["User Service<br/>ECS Fargate"]
        ProductService["Product Service<br/>ECS Fargate"]
        OrderService["Order Service<br/>ECS Fargate"]
        PaymentService["Payment Service<br/>ECS Fargate"]
        NotificationService["Notification Service<br/>ECS Fargate"]
    end
    
    subgraph DataTier["Private Subnet - Data Tier"]
        RDS_User["RDS PostgreSQL<br/>(Multi-AZ)<br/>User DB"]
        DynamoDB["DynamoDB<br/>Product Catalog"]
        RDS_Order["RDS PostgreSQL<br/>(Multi-AZ)<br/>Order DB"]
        RDS_Payment["RDS PostgreSQL<br/>(Multi-AZ)<br/>Payment DB"]
        ElastiCache["ElastiCache<br/>Redis Cluster"]
    end
    
    subgraph AWSServices["AWS Managed Services"]
        SQS["AWS SQS"]
        SNS["AWS SNS"]
        S3["AWS S3<br/>Product Images"]
        CloudWatch["CloudWatch<br/>Logs & Metrics"]
        SecretsManager["Secrets Manager"]
    end
    
    Users --> ALB
    ALB --> APIGateway1
    ALB --> APIGateway2
    
    APIGateway1 --> UserService
    APIGateway1 --> ProductService
    APIGateway1 --> OrderService
    APIGateway2 --> UserService
    APIGateway2 --> ProductService
    APIGateway2 --> OrderService
    
    UserService --> RDS_User
    UserService --> ElastiCache
    ProductService --> DynamoDB
    ProductService --> S3
    ProductService --> ElastiCache
    OrderService --> RDS_Order
    OrderService --> PaymentService
    OrderService --> ElastiCache
    PaymentService --> RDS_Payment
    
    OrderService --> SQS
    PaymentService --> SQS
    SQS --> NotificationService
    NotificationService --> SNS
    
    UserService -.->|Logs| CloudWatch
    ProductService -.->|Logs| CloudWatch
    OrderService -.->|Logs| CloudWatch
    PaymentService -.->|Logs| CloudWatch
    NotificationService -.->|Logs| CloudWatch
    
    UserService -.->|Secrets| SecretsManager
    ProductService -.->|Secrets| SecretsManager
    OrderService -.->|Secrets| SecretsManager
    PaymentService -.->|Secrets| SecretsManager
    
    style PublicSubnet fill:#e3f2fd
    style PrivateSubnet fill:#fff3e0
    style DataTier fill:#f3e5f5
    style AWSServices fill:#e8f5e9
    style Internet fill:#fce4ec
```

### 12.5 Monitoring & Observability

**CloudWatch Logs:**
- Log groups per service
- Log retention: 30 days
- Structured JSON logging

**CloudWatch Metrics:**
- Request count
- Error rate
- Latency (p50, p95, p99)
- Custom business metrics

**Alarms:**
- High error rate (>5%)
- High latency (p95 > 500ms)
- Low instance count
- Database connection errors

**AWS X-Ray (Future):**
- End-to-end request tracing
- Service map visualization
- Performance bottleneck detection

---

## 13. Project Structure

```
go-micros-market/
├── .github/
│   └── workflows/
│       ├── ci.yml
│       └── deploy.yml
├── services/
│   ├── user-service/
│   │   ├── cmd/
│   │   │   └── main.go
│   │   ├── internal/
│   │   │   ├── domain/
│   │   │   ├── repository/
│   │   │   ├── service/
│   │   │   ├── handler/
│   │   │   └── middleware/
│   │   ├── pkg/
│   │   ├── migrations/
│   │   ├── Dockerfile
│   │   └── go.mod
│   ├── product-service/
│   ├── order-service/
│   ├── payment-service/
│   ├── notification-service/
│   └── api-gateway/
├── shared/
│   ├── proto/
│   │   ├── user.proto
│   │   ├── product.proto
│   │   └── order.proto
│   ├── pkg/
│   │   ├── logger/
│   │   ├── errors/
│   │   ├── config/
│   │   └── jwt/
│   └── types/
├── infrastructure/
│   ├── docker-compose.yml
│   ├── cloudformation/
│   │   ├── vpc.yml
│   │   ├── ecs.yml
│   │   ├── rds.yml
│   │   └── dynamodb.yml
│   └── scripts/
├── docs/
│   ├── api/
│   │   └── openapi.yml
│   ├── architecture/
│   └── deployment/
├── tests/
│   ├── integration/
│   └── e2e/
├── .gitignore
├── README.md
├── SPEC.md
├── Makefile
└── go.work
```

---

## 14. Success Metrics

### 14.1 Technical Metrics
- ✅ 80%+ test coverage across all services
- ✅ API response time < 200ms (p95)
- ✅ 99.9% uptime
- ✅ Zero critical security vulnerabilities
- ✅ All linting checks passing

### 14.2 Learning Metrics
- ✅ Completed all 6 implementation phases
- ✅ Covered 15+ AWS services
- ✅ Implemented 10+ Go design patterns
- ✅ Built 6 production-ready microservices
- ✅ Deployed to AWS with IaC

### 14.3 AWS Certification Readiness
- ✅ Hands-on experience with core AWS services
- ✅ Understanding of security best practices
- ✅ Knowledge of deployment strategies
- ✅ Experience with monitoring and logging
- ✅ Familiarity with cost optimization

---

## 15. Resources & References

### 15.1 Go Learning
- Official Go Documentation: https://go.dev/doc/
- Effective Go: https://go.dev/doc/effective_go
- Go by Example: https://gobyexample.com/
- Uber Go Style Guide: https://github.com/uber-go/guide

### 15.2 Microservices
- Building Microservices (Sam Newman)
- Microservices Patterns (Chris Richardson)
- Domain-Driven Design (Eric Evans)

### 15.3 AWS
- AWS Developer Certification Guide
- AWS Well-Architected Framework
- AWS SDK for Go v2: https://aws.github.io/aws-sdk-go-v2/

### 15.4 Tools
- Docker Documentation: https://docs.docker.com/
- PostgreSQL Documentation: https://www.postgresql.org/docs/
- DynamoDB Developer Guide
- Redis Documentation: https://redis.io/docs/

---

## 16. Next Steps

After completing this specification review, we'll proceed with:

1. **Phase 1 - Week 1-2**: Foundation setup
   - Initialize project structure
   - Set up Docker Compose
   - Build User Service
   - Implement JWT authentication
   - Write comprehensive tests

2. **Validation Checkpoint**: 
   - Test all endpoints with Postman
   - Verify Docker setup
   - Review code quality

3. **Progress Tracking**:
   - Weekly progress reviews
   - Update SPEC.md with learnings
   - Document challenges and solutions

---

**Ready to start building?** 🚀

Let's begin with Phase 1: Setting up the project foundation and building the User Service!

