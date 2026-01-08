# Majoo Blog API

A comprehensive blog API built with Go (Golang) using clean architecture principles. This project demonstrates modern backend development practices with JWT authentication, caching, and comprehensive API documentation.

## 🚀 Quick Start

### Using Docker (Recommended)

```bash
# Clone the repository
git clone <repository-url>
cd majoo-technical-test

# Generate RSA keys for JWT (required)
./scripts/generate-jwt-keys.sh

# Start all services
docker-compose up -d

# Run database migrations
docker-compose exec majoo-blog make migrate.up

# Seed sample data (optional)
docker-compose exec majoo-blog make seed

# Access the API
curl http://localhost:8080/majoo-blog/v1/auth/register

# View API documentation
open http://localhost:8080/swagger/  # Swagger UI (when app is running)
open http://localhost:8081          # Swagger UI (Docker development)

# Run unit tests
make test

# Run tests with coverage report
make test.coverage
```

### Local Development

#### Prerequisites

- Go 1.21+
- PostgreSQL 15+
- Redis 7+
- Migrate CLI tool

#### Setup

```bash
# Install dependencies
go mod tidy

# Copy environment file
cp .env.example .env

# Generate JWT RSA key pairs
openssl genrsa -out private.pem 2048
openssl rsa -in private.pem -pubout -out public.pem

# Update .env with your keys and database credentials

# Run database migrations
make migrate.up

# Seed sample data (optional)
make seed

# Start the server
make run

# Generate Swagger documentation
make swag

# Run tests with coverage
go test ./internal/usecase/... -cover -v
```

## 🏗️ Architecture

### Clean Architecture Overview

This project follows **Clean Architecture** principles with clear separation of concerns:

```
cmd/
├── http/           # Application entry point
pkg/
├── config/         # Configuration management
├── di/            # Dependency injection
├── errors/        # Error handling
├── middleware/    # HTTP middlewares
├── resource/      # External resources (DB, Redis, etc.)
└── utils/         # Utility functions

internal/
├── inbound/       # Delivery layer (HTTP handlers)
│   └── http/
├── usecase/       # Business logic layer
├── outbound/      # Data access layer
│   ├── repository/ # Database operations
│   └── cache/     # Redis operations
└── model/         # Data transfer objects
```

### Dependency Flow

```
HTTP Layer → Usecase Layer → Repository/Cache Layer → Database/Redis
```

### Key Architectural Decisions

1. **Dependency Injection**: Uses Uber's `dig` container for clean dependency management
2. **Interface Segregation**: Each layer communicates through well-defined interfaces
3. **Error Handling**: Centralized error handling with consistent API responses
4. **Caching Strategy**: Redis caching with TTL for improved performance
5. **Database**: PostgreSQL with GORM ORM for robust data persistence

## 🧪 Testing

### Coverage Report

This project maintains high test coverage across all business logic layers:

| Package              | Coverage  | Test Cases   | Test Types                                       |
| -------------------- | --------- | ------------ | ------------------------------------------------ |
| **Articles Usecase** | **100%**  | 23 cases     | Create, Get, GetAll, GetByAuthor, Update, Delete |
| **Users Usecase**    | **100%**  | 8 cases      | Login, Register                                  |
| **Token Usecase**    | **84%**   | 8 cases      | AuthToken, RefreshToken                          |
| **Overall Average**  | **94.7%** | **39 total** | Unit Tests                                       |

### Test Architecture

#### Pattern & Structure

- **Test Suite Pattern**: Using `testify/suite` for organized test structure
- **Mock-based Testing**: Comprehensive mocking of dependencies (repositories, shared services, token services)
- **Table-driven Tests**: Structured test cases covering error scenarios and success paths
- **Conditional Mock Setup**: Smart mock expectations based on test flow

#### Test Categories

##### **Articles Usecase Tests** (23 test cases)

- **Create**: Error & success scenarios with user validation
- **Get**: Article not found, database errors, success with tags
- **GetAll**: Error handling, default/custom limits, pagination
- **GetByAuthor**: User validation, error handling, success scenarios
- **Update**: Partial updates, tag management, error scenarios
- **Delete**: Article validation, error handling, success confirmation

##### **Users Usecase Tests** (8 test cases)

- **Login**: Invalid credentials, database errors, JWT token generation
- **Register**: Password encryption, user creation, error handling

##### **Token Usecase Tests** (8 test cases)

- **AuthToken**: JWT generation with RSA signing, token validation
- **RefreshToken**: Token parsing, user ID validation, signing method validation, error scenarios

### Running Tests

```bash
# Run all tests with coverage
go test ./internal/usecase/... -cover -v

# Generate coverage report
go test ./internal/usecase/... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html

# Run specific package tests
go test ./internal/usecase/articles -v
go test ./internal/usecase/users -v
go test ./internal/usecase/token -v

# Run tests with race detection
go test -race ./internal/usecase/...
```

### Test Quality Features

- **Real Cryptography Testing**: Token tests use actual RSA key pairs for JWT validation
- **Comprehensive Error Path Coverage**: Testing malformed tokens, database errors, validation failures
- **Mock Isolation**: Each test has clean mock setup/teardown
- **Integration Flow Testing**: RefreshToken tests integrate with AuthToken generation
- **Edge Case Coverage**: Empty inputs, invalid formats, boundary conditions

## 🛠️ Technology Stack

### Backend Framework & Language

- **Go 1.21**: Chosen for excellent performance, concurrent processing, and strong typing
- **Fiber v2**: Fast HTTP framework with Express-like API, chosen for speed and ease of use

### Database & Caching

- **PostgreSQL 15**: Robust ACID-compliant database with excellent JSON support
- **Redis 7**: High-performance in-memory cache for session management and data caching
- **GORM**: Feature-rich ORM with good Go integration and migration support

### Authentication & Security

- **JWT (RS256)**: Stateless authentication with RSA public/private key signing
- **bcrypt**: Secure password hashing with salt
- **Middleware**: Request validation, authentication, and CORS handling

### Development & DevOps

- **Docker**: Containerization for consistent development and deployment
- **Docker Compose**: Multi-service orchestration
- **Migrate**: Database schema versioning and migration management
- **Swagger/OpenAPI 3.0**: Interactive API documentation with testing capabilities

### Architecture Patterns

- **Clean Architecture**: Clear separation of business logic from external concerns
- **Repository Pattern**: Abstraction of data access logic
- **Dependency Injection**: Loose coupling and testability
- **Caching Pattern**: Performance optimization with Redis

## 🎯 Sample Data

The project includes database seeders with sample data for testing and development:

### Sample Users

All sample users use the password: `password123`

| Username     | Email                    | Role   |
| ------------ | ------------------------ | ------ |
| john_doe     | john.doe@example.com     | Author |
| jane_smith   | jane.smith@example.com   | Author |
| mike_johnson | mike.johnson@example.com | Author |
| sarah_wilson | sarah.wilson@example.com | Author |
| alex_brown   | alex.brown@example.com   | Author |

### Sample Articles

The seeder creates 10 sample articles covering various tech topics:

- Getting Started with Go
- Building REST APIs with Fiber
- Database Design Best Practices
- Introduction to Clean Architecture
- JWT Authentication in Go
- Redis Caching Strategies
- Docker Best Practices
- Microservices vs Monolith
- API Documentation with Swagger
- Testing Go Applications

### Sample Tags

Each article includes relevant tags like:

- `golang`, `programming`, `tutorial`
- `fiber`, `rest-api`, `web-development`
- `database`, `postgresql`, `design`
- `architecture`, `clean-code`, `security`
- And many more...

### Seeder Commands

```bash
# Run all migrations including seeder
make migrate.up

# Or run seeder specifically
make seed

# Remove seeded data
make seed.down
```

### Testing with Sample Data

```bash
# Login with sample user
curl -X POST http://localhost:8080/majoo-blog/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john.doe@example.com",
    "password": "password123"
  }'

# Use the returned token to access protected endpoints
curl -X GET http://localhost:8080/majoo-blog/v1/articles \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

## � Swagger API Documentation

This project includes comprehensive **Swagger/OpenAPI 3.0** documentation for all API endpoints.

### Accessing Swagger UI

**Local Development:**

```bash
# Generate swagger docs
make swag

# Start the server
make run

# Access Swagger UI
open http://localhost:8080/swagger/
```

**Docker Development:**

```bash
# Start services
docker-compose up -d

# Access Swagger UI (dedicated service)
open http://localhost:8081

# Or access through main app (if running)
open http://localhost:8080/swagger/
```

### Swagger Features

- **Interactive API Testing**: Test all endpoints directly from the browser
- **Request/Response Examples**: Complete examples for all API calls
- **Authentication Support**: Built-in Bearer token authentication
- **Model Schemas**: Detailed request and response models
- **Error Documentation**: All possible error codes and responses

### Swagger Configuration

Swagger is configured with:

- **Base URL**: `/majoo-blog/v1`
- **Security**: Bearer JWT token authentication
- **Host**: `localhost:8080` (configurable)
- **Schemes**: HTTP/HTTPS support

### API Groups

1. **Authentication** (`/auth`)

   - User registration
   - Login
   - Token refresh

2. **Articles** (`/articles`)
   - Create, read, update, delete articles
   - List articles with pagination
   - Filter articles by author

## �📚 API Documentation

### Authentication Endpoints

#### Register User

```http
POST /majoo-blog/v1/auth/register
Content-Type: application/json

{
  "username": "johndoe",
  "email": "john@example.com",
  "password": "password123"
}
```

#### Login

```http
POST /majoo-blog/v1/auth/login
Content-Type: application/json

{
  "email": "john@example.com",
  "password": "password123"
}
```

#### Refresh Token

```http
POST /majoo-blog/v1/auth/refresh-token
Content-Type: application/json

{
  "refresh_token": "your_refresh_token_here"
}
```

### Article Endpoints (Authenticated)

All article endpoints require `Authorization: Bearer <token>` header.

#### Create Article

```http
POST /majoo-blog/v1/articles
Authorization: Bearer <token>
Content-Type: application/json

{
  "title": "My First Article",
  "content": "This is the content of my article...",
  "tags": ["tech", "golang", "api"]
}
```

#### Get All Articles

```http
GET /majoo-blog/v1/articles?limit=10&page=1
Authorization: Bearer <token>
```

#### Get Article by ID

```http
GET /majoo-blog/v1/articles/{id}
Authorization: Bearer <token>
```

#### Get Articles by Current User

```http
GET /majoo-blog/v1/articles/author?limit=10&page=1
Authorization: Bearer <token>
```

#### Update Article

```http
PUT /majoo-blog/v1/articles
Authorization: Bearer <token>
Content-Type: application/json

{
  "id": 1,
  "title": "Updated Title",
  "content": "Updated content...",
  "tags": ["updated", "tech"]
}
```

#### Delete Article

```http
DELETE /majoo-blog/v1/articles/{id}
Authorization: Bearer <token>
```

## �️ Available Commands

```bash
# Development
make run              # Start the server locally
make swag             # Generate Swagger documentation from code annotations

# Database
make migrate NAME=name    # Create new migration
make migrate.up           # Run all migrations
make migrate.down         # Rollback migrations
make seed                 # Run database seeder
make seed.down            # Remove seeded data

# Docker
docker-compose up -d      # Start development environment with Swagger UI
docker-compose down       # Stop development environment
```

**Note**: Always run `make swag` after adding or modifying API endpoints to update the Swagger documentation.

## �🚀 Deployment

### Production Deployment

1. **Environment Setup**:

   ```bash
   # Production environment variables
   export SERVER_HOST=0.0.0.0
   export SERVER_PORT=8080
   export POSTGRES_HOST=your-db-host
   export REDIS_ADDRESS=your-redis-host:6379
   # ... other environment variables
   ```

2. **Database Setup**:

   ```bash
   # Run migrations
   make migrate.up

   # For development/testing, optionally seed sample data
   # DO NOT run this in production
   make seed
   ```

3. **Docker Production**:

   ```bash
   # Build production image
   docker build -t majoo-blog:latest .

   # Run with production compose
   docker-compose -f docker-compose.prod.yml up -d
   ```

4. **Kubernetes Deployment**:
   ```bash
   # Apply Kubernetes manifests
   kubectl apply -f k8s/
   ```

### Health Checks

The application provides health check endpoints:

- `GET /health` - Application health status
- `GET /ready` - Readiness probe for Kubernetes

## ⚠️ Known Limitations

### Current Limitations

1. **Authentication**:

   - No OAuth2/OpenID Connect integration
   - No role-based access control (RBAC)
   - No account verification/email confirmation

2. **Articles**:

   - No rich text editor support
   - No image upload functionality
   - No article versioning/revision history
   - No article categories beyond tags

3. **Performance**:

   - No database connection pooling optimization
   - No CDN integration for static assets
   - No database read replicas for scaling

4. **Monitoring**:

   - No metrics collection (Prometheus)
   - No distributed tracing
   - No structured logging with correlation IDs

5. **Security**:

   - No rate limiting implementation
   - No API key management
   - No request/response encryption

6. **Testing**:
   - ✅ **Comprehensive unit test coverage implemented**:
     - **Articles Usecase**: 100% coverage (23 test cases)
     - **Users Usecase**: 100% coverage (8 test cases)
     - **Token Usecase**: 84% coverage (8 test cases)
     - **Overall Usecase Coverage**: 94.7% average
   - ❌ No integration tests yet
   - ❌ No load testing implementation

## 🔮 Future Improvements

### Short-term Improvements (1-2 months)

1. **Testing Enhancement**:

   - ✅ **COMPLETED**: Comprehensive unit tests implemented (94.7% average coverage)
   - 🔄 **IN PROGRESS**: Add integration tests for API endpoints
   - 📋 **TODO**: Set up automated testing in CI/CD pipeline

2. **Security Improvements**:

   - Implement rate limiting middleware
   - Add request validation and sanitization
   - Implement API key authentication option

3. **Monitoring & Observability**:

   - Add Prometheus metrics collection
   - Implement structured logging with correlation IDs
   - Add health check endpoints with detailed status

4. **Performance Optimization**:
   - Implement database query optimization
   - Add connection pooling configuration
   - Implement graceful shutdown

### Medium-term Improvements (3-6 months)

1. **Feature Enhancements**:

   - Implement role-based access control (RBAC)
   - Add article categories and advanced tagging
   - Implement article search functionality
   - Add user profile management

2. **Infrastructure**:

   - Set up Kubernetes deployment manifests
   - Implement horizontal auto-scaling
   - Add database migration rollback capabilities
   - Implement backup and disaster recovery

3. **API Improvements**:
   - Implement GraphQL endpoints
   - Add API versioning strategy
   - Implement webhook notifications
   - Add bulk operations support

### Long-term Improvements (6+ months)

1. **Microservices Evolution**:

   - Split into domain-specific microservices
   - Implement event-driven architecture
   - Add service mesh integration (Istio)
   - Implement distributed caching

2. **Advanced Features**:

   - Real-time notifications (WebSocket/SSE)
   - Content recommendation system
   - Multi-language support (i18n)
   - Advanced analytics and reporting

3. **Platform Integration**:
   - OAuth2/OpenID Connect providers
   - Third-party integrations (social media, CMS)
   - Mobile app API optimization
   - CDN integration for global distribution

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/amazing-feature`
3. Commit your changes: `git commit -m 'Add amazing feature'`
4. Push to the branch: `git push origin feature/amazing-feature`
5. Open a Pull Request

### Development Guidelines

- Follow Go coding standards and conventions
- Write comprehensive tests for new features
- Update documentation for API changes
- Use semantic versioning for releases
- Follow conventional commit messages

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [Fiber](https://github.com/gofiber/fiber) - Web framework
- [GORM](https://gorm.io/) - ORM library
- [Uber Dig](https://github.com/uber-go/dig) - Dependency injection
- [Redis](https://redis.io/) - In-memory data structure store
- [PostgreSQL](https://www.postgresql.org/) - Relational database

---

**Note**: This is a technical test project demonstrating modern Go backend development practices. For production use, please review and implement additional security measures and performance optimizations based on your specific requirements.
