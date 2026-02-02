# License Management System - Implementation Guide

## Project Structure

The implementation follows Clean Architecture principles with clear separation of concerns:

```
license-management/
├── cmd/server/main.go          # Application entry point
├── internal/
│   ├── config/                 # Configuration management
│   ├── domain/                 # Domain models (entities)
│   ├── repository/             # Data access layer
│   ├── service/                # Business logic layer
│   ├── handler/                 # HTTP handlers
│   ├── middleware/             # HTTP middleware
│   ├── database/               # Database setup & migrations
│   ├── utils/                  # Utilities (JWT, password, errors)
│   └── dto/                    # Data Transfer Objects
├── go.mod                      # Go module dependencies
└── ARCHITECTURE.md             # Detailed architecture documentation
```

## Getting Started

### Prerequisites

- Go 1.21 or higher
- SQLite3 (included with Go SQLite driver)

### Installation

1. **Clone and navigate to the project:**
```bash
cd "assignment (5)"
```

2. **Install dependencies:**
```bash
go mod download
```

3. **Set up environment variables (optional):**
```bash
cp .env.example .env
# Edit .env with your configuration
```

4. **Run the application:**
```bash
go run cmd/server/main.go
```

The server will start on port 8080 by default.

## API Endpoints

### Authentication (No Auth Required)

- `POST /api/admin/login` - Admin login
- `POST /api/customer/login` - Customer login
- `POST /api/customer/signup` - Customer signup
- `POST /sdk/auth/login` - SDK authentication

### Admin Endpoints (JWT Required)

- `GET /api/v1/admin/dashboard` - Dashboard statistics
- `GET /api/v1/admin/customers` - List customers
- `POST /api/v1/admin/customers` - Create customer
- `GET /api/v1/admin/customers/:id` - Get customer
- `PUT /api/v1/admin/customers/:id` - Update customer
- `DELETE /api/v1/admin/customers/:id` - Delete customer
- `GET /api/v1/admin/subscription-packs` - List packs
- `POST /api/v1/admin/subscription-packs` - Create pack
- `PUT /api/v1/admin/subscription-packs/:id` - Update pack
- `DELETE /api/v1/admin/subscription-packs/:id` - Delete pack
- `GET /api/v1/admin/subscriptions` - List subscriptions
- `POST /api/v1/admin/subscriptions/:id/approve` - Approve subscription
- `POST /api/v1/admin/customers/:id/assign-subscription` - Assign subscription
- `DELETE /api/v1/admin/customers/:id/subscription/:sub_id` - Unassign subscription

### Customer Endpoints (JWT Required)

- `GET /api/v1/customer/subscription` - Get current subscription
- `POST /api/v1/customer/subscription` - Request subscription
- `DELETE /api/v1/customer/subscription` - Deactivate subscription
- `GET /api/v1/customer/subscription-history` - Get subscription history

### SDK Endpoints (API Key Required)

- `GET /sdk/v1/subscription` - Get current subscription
- `POST /sdk/v1/subscription` - Request subscription
- `DELETE /sdk/v1/subscription` - Deactivate subscription
- `GET /sdk/v1/subscription-history` - Get subscription history

## Authentication

### JWT Authentication (Frontend)

1. Login via `/api/admin/login` or `/api/customer/login`
2. Receive JWT token in response
3. Include token in requests: `Authorization: Bearer <token>`

### API Key Authentication (SDK)

1. Authenticate via `/sdk/auth/login`
2. Receive API key in response
3. Include key in requests: `X-API-Key: <api_key>`

## Database

The system uses SQLite by default (can be configured for PostgreSQL).

Database file: `license_management.db` (created automatically)

Migrations run automatically on startup.

## Testing the API

### Example: Admin Login

```bash
curl -X POST http://localhost:8080/api/admin/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"admin_password"}'
```

### Example: Get Dashboard (with JWT)

```bash
curl -X GET http://localhost:8080/api/v1/admin/dashboard \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### Example: SDK Authentication

```bash
curl -X POST http://localhost:8080/sdk/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"customer@example.com","password":"customer_password"}'
```

## Key Features Implemented

✅ Clean Architecture with separation of concerns
✅ JWT authentication for frontend APIs
✅ API Key authentication for SDK
✅ Role-based access control (Admin/Customer)
✅ Subscription lifecycle management
✅ Soft delete for customers and packs
✅ Pagination support
✅ Comprehensive error handling
✅ Database migrations
✅ Configuration management
✅ Graceful shutdown

## Architecture Highlights

- **Repository Pattern**: Abstracts data access for testability
- **Service Layer**: Encapsulates business logic
- **DTO Pattern**: Separates API contracts from domain models
- **Middleware**: Handles authentication, logging, error recovery
- **Dependency Injection**: All dependencies injected via constructors

## Next Steps

1. Add unit tests for services and repositories
2. Add integration tests for API endpoints
3. Implement rate limiting
4. Add request validation middleware
5. Implement background jobs for subscription expiry
6. Add comprehensive logging
7. Add metrics and monitoring
8. Dockerize the application

## Notes

- Default JWT secret is "change-this-secret-in-production" - change in production!
- SQLite is used for simplicity - switch to PostgreSQL for production
- Customer email search in list endpoint is simplified - enhance with JOIN for production
