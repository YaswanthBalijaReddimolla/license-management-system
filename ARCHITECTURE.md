# License Management System - Architecture Design

## Architecture Overview

This system follows **Clean Architecture** principles with clear separation of concerns, dependency inversion, and testability.

## Project Structure

```
license-management/
├── cmd/
│   └── server/
│       └── main.go                 # Application entry point
├── internal/
│   ├── config/                     # Configuration management
│   │   └── config.go
│   ├── domain/                     # Domain models (entities)
│   │   ├── user.go
│   │   ├── customer.go
│   │   ├── subscription_pack.go
│   │   └── subscription.go
│   ├── repository/                 # Data access layer
│   │   ├── interfaces.go           # Repository interfaces
│   │   ├── user_repository.go
│   │   ├── customer_repository.go
│   │   ├── pack_repository.go
│   │   └── subscription_repository.go
│   ├── service/                    # Business logic layer
│   │   ├── auth_service.go
│   │   ├── customer_service.go
│   │   ├── pack_service.go
│   │   └── subscription_service.go
│   ├── handler/                    # HTTP handlers
│   │   ├── auth_handler.go
│   │   ├── admin_handler.go
│   │   ├── customer_handler.go
│   │   └── sdk_handler.go
│   ├── middleware/                 # HTTP middleware
│   │   ├── auth.go                 # JWT & API Key auth
│   │   ├── logger.go
│   │   └── error_handler.go
│   ├── database/                   # Database setup
│   │   ├── connection.go
│   │   └── migrations/
│   │       └── 001_initial_schema.sql
│   ├── utils/                      # Utilities
│   │   ├── jwt.go
│   │   ├── password.go
│   │   ├── errors.go
│   │   └── response.go
│   └── dto/                        # Data Transfer Objects
│       ├── auth_dto.go
│       ├── customer_dto.go
│       ├── pack_dto.go
│       └── subscription_dto.go
├── pkg/                            # Shared packages (if needed)
├── migrations/                     # Database migration files
├── go.mod
├── go.sum
├── .env.example
├── Dockerfile
├── docker-compose.yml
└── README.md

```

## Layer Responsibilities

### 1. Domain Layer (`internal/domain/`)
- **Purpose**: Core business entities with no external dependencies
- **Contains**: Pure Go structs representing business entities
- **Rules**: No database tags, no external imports (except standard library)

### 2. Repository Layer (`internal/repository/`)
- **Purpose**: Data persistence abstraction
- **Pattern**: Interface-based design for testability
- **Responsibilities**:
  - CRUD operations
  - Query building
  - Transaction management
  - Soft delete handling

### 3. Service Layer (`internal/service/`)
- **Purpose**: Business logic orchestration
- **Responsibilities**:
  - Business rule enforcement
  - State transitions
  - Validation
  - Transaction coordination
  - Error handling

### 4. Handler Layer (`internal/handler/`)
- **Purpose**: HTTP request/response handling
- **Responsibilities**:
  - Request parsing
  - Response formatting
  - HTTP status code management
  - DTO conversion

### 5. Middleware Layer (`internal/middleware/`)
- **Purpose**: Cross-cutting concerns
- **Components**:
  - Authentication (JWT & API Key)
  - Authorization (role-based)
  - Logging
  - Error recovery
  - CORS

## Key Design Patterns

### 1. Repository Pattern
- Abstracts data access
- Enables easy testing with mocks
- Supports multiple database backends

### 2. Dependency Injection
- Constructor injection for all dependencies
- Interfaces for all external dependencies
- Easy to test and maintain

### 3. Service Layer Pattern
- Encapsulates business logic
- Coordinates between repositories
- Enforces business rules

### 4. DTO Pattern
- Separates API contracts from domain models
- Handles request/response transformation
- Validates input data

## Authentication Architecture

### JWT Authentication (Frontend)
1. User logs in → Auth service validates credentials
2. JWT token generated with claims (user_id, role, email)
3. Token stored in response, client includes in `Authorization: Bearer <token>`
4. Middleware validates token on protected routes
5. Claims extracted and stored in context

### API Key Authentication (SDK)
1. SDK client authenticates with email/password
2. System generates unique API key
3. API key stored in database linked to user
4. Client includes key in `X-API-Key` header
5. Middleware validates key and loads user context

## Database Design

### Tables
1. **users**: Authentication and authorization
2. **customers**: Customer profile (1:1 with users)
3. **subscription_packs**: Available subscription plans
4. **subscriptions**: Subscription lifecycle tracking
5. **sdk_api_keys**: API keys for SDK authentication (new)

### Relationships
- users (1) ←→ (1) customers
- customers (1) ←→ (N) subscriptions
- subscription_packs (1) ←→ (N) subscriptions

### Indexes
- users.email (unique)
- customers.user_id (unique)
- subscriptions.customer_id
- subscriptions.status
- subscription_packs.sku (unique)
- sdk_api_keys.api_key (unique)

## Subscription Lifecycle Management

### State Machine
```
requested → approved → active → inactive/expired
```

### Business Rules
1. Only one active subscription per customer
2. New subscriptions activate after current expires
3. Customer requests require admin approval
4. Admin can directly assign (bypasses approval)
5. Expired subscriptions cannot be reactivated

### Service Logic
- `RequestSubscription()`: Creates subscription in 'requested' state
- `ApproveSubscription()`: Transitions to 'approved' state
- `AssignSubscription()`: Activates subscription, sets expiry
- `DeactivateSubscription()`: Sets to 'inactive' state
- `CheckExpiredSubscriptions()`: Background job to expire subscriptions

## Error Handling Strategy

### Error Types
1. **ValidationError**: Input validation failures (400)
2. **NotFoundError**: Resource not found (404)
3. **UnauthorizedError**: Authentication failures (401)
4. **ForbiddenError**: Authorization failures (403)
5. **ConflictError**: Business rule violations (409)
6. **InternalError**: System errors (500)

### Error Response Format
```json
{
  "success": false,
  "message": "Error description",
  "code": "ERROR_CODE"
}
```

## Configuration Management

### Environment Variables
- `DATABASE_URL`: Database connection string
- `JWT_SECRET`: Secret for JWT signing
- `JWT_EXPIRY`: Token expiration time (seconds)
- `API_PORT`: Server port
- `LOG_LEVEL`: Logging level
- `ENVIRONMENT`: dev/staging/prod

## Security Considerations

1. **Password Hashing**: bcrypt with cost factor 12
2. **JWT Signing**: HS256 with strong secret
3. **API Key Generation**: Cryptographically secure random
4. **SQL Injection**: Parameterized queries only
5. **CORS**: Configurable origins
6. **Rate Limiting**: Per-endpoint limits (future enhancement)

## Testing Strategy

### Unit Tests
- Service layer business logic
- Repository data access
- Utility functions

### Integration Tests
- API endpoints
- Database operations
- Authentication flows

### Test Structure
```
internal/
├── service/
│   └── *_service_test.go
├── repository/
│   └── *_repository_test.go
└── handler/
    └── *_handler_test.go
```

## Deployment Architecture

### Development
- SQLite database
- Single binary
- Hot reload with air

### Production
- PostgreSQL database
- Docker containerization
- Environment-based configuration
- Health check endpoints

## Performance Considerations

1. **Database Indexing**: All foreign keys and search fields indexed
2. **Connection Pooling**: Database connection pool configuration
3. **Query Optimization**: Efficient joins and pagination
4. **Caching**: Future enhancement for frequently accessed data
5. **Pagination**: All list endpoints support pagination

## Scalability Considerations

1. **Stateless Design**: JWT tokens enable horizontal scaling
2. **Database Connection Pool**: Handles concurrent requests
3. **Repository Pattern**: Easy to add caching layer
4. **Service Layer**: Business logic separated from infrastructure

## Monitoring & Observability

1. **Structured Logging**: JSON format with correlation IDs
2. **Error Tracking**: Centralized error logging
3. **Metrics**: Request duration, error rates (future)
4. **Health Checks**: `/health` endpoint
