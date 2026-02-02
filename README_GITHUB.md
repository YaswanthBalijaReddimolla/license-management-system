# License Management System

A comprehensive REST API for managing licenses, subscriptions, and customers. Built with Go, Gin framework, and SQLite/PostgreSQL.

## 🚀 Features

- **User Management**: Admin and customer authentication with JWT
- **Subscription Management**: Complete lifecycle management (request → approve → active → inactive/expired)
- **Customer Management**: Full CRUD operations with soft delete
- **Subscription Packs**: Create and manage subscription plans
- **SDK Integration**: API key-based authentication for mobile/desktop apps
- **Dashboard**: Admin dashboard with analytics and statistics
- **Clean Architecture**: Repository pattern, service layer, dependency injection

## 📋 Requirements

- Go 1.18 or higher
- SQLite3 (included) or PostgreSQL
- Make (optional, for convenience commands)

## 🛠️ Installation

1. **Clone the repository:**
```bash
git clone https://github.com/yourusername/license-management-system.git
cd license-management-system
```

2. **Install dependencies:**
```bash
go mod download
```

3. **Set up environment (optional):**
```bash
cp .env.example .env
# Edit .env with your configuration
```

4. **Create admin user:**
```bash
go run scripts/seed_admin.go
```

5. **Run the server:**
```bash
go run cmd/server/main.go
```

The server will start on `http://localhost:8080`

## 📚 API Documentation

- **OpenAPI Spec**: See `openapi.yaml`
- **cURL Commands**: See `API_CURL_COMMANDS.md`
- **Quick Start**: See `QUICK_START.md`

## 🔑 Default Credentials

**Admin:**
- Email: `admin@example.com`
- Password: `admin123`

⚠️ **Change these in production!**

## 📖 Usage Examples

### Login as Admin
```bash
curl -X POST http://localhost:8080/api/admin/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"admin123"}'
```

### Get Dashboard
```bash
curl -X GET http://localhost:8080/api/v1/admin/dashboard \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

See `API_CURL_COMMANDS.md` for complete API reference.

## 🏗️ Architecture

The project follows Clean Architecture principles:

```
├── cmd/server/          # Application entry point
├── internal/
│   ├── domain/          # Business entities
│   ├── repository/      # Data access layer
│   ├── service/         # Business logic
│   ├── handler/         # HTTP handlers
│   ├── middleware/      # HTTP middleware
│   ├── database/        # Database setup
│   ├── utils/          # Utilities
│   └── dto/            # Data Transfer Objects
└── scripts/            # Utility scripts
```

See `ARCHITECTURE.md` for detailed architecture documentation.

## 🧪 Testing

```bash
# Run tests (when implemented)
go test ./...

# Test API endpoints
./test_api.sh
```

## 📝 API Endpoints

### Authentication
- `POST /api/admin/login` - Admin login
- `POST /api/customer/login` - Customer login
- `POST /api/customer/signup` - Customer signup
- `POST /sdk/auth/login` - SDK authentication

### Admin (JWT Required)
- `GET /api/v1/admin/dashboard` - Dashboard
- `GET /api/v1/admin/customers` - List customers
- `POST /api/v1/admin/customers` - Create customer
- `GET /api/v1/admin/subscription-packs` - List packs
- `POST /api/v1/admin/subscription-packs` - Create pack
- And more...

### Customer (JWT Required)
- `GET /api/v1/customer/subscription` - Get subscription
- `POST /api/v1/customer/subscription` - Request subscription
- `GET /api/v1/customer/subscription-history` - History

### SDK (API Key Required)
- `GET /sdk/v1/subscription` - Get subscription
- `POST /sdk/v1/subscription` - Request subscription
- `GET /sdk/v1/subscription-history` - History

## 🔒 Security

- Password hashing with bcrypt (cost factor 12)
- JWT token authentication
- API key authentication for SDK
- Role-based access control
- SQL injection prevention (parameterized queries)

## 📦 Technology Stack

- **Framework**: Gin (Go)
- **Database**: SQLite (dev) / PostgreSQL (prod)
- **Authentication**: JWT + API Keys
- **Documentation**: OpenAPI 3.0

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License.

## 👤 Author

Your Name

## 🙏 Acknowledgments

- Gin Web Framework
- OpenAPI Specification
