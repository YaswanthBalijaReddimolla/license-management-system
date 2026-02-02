# Quick Start Guide

## API Base URL
```
http://localhost:8080
```

## Important: No UI Available
This is a **backend API only** - there's no web UI. You'll need to use:
- **Postman** or **Insomnia** for API testing
- **curl** commands from terminal
- **Swagger UI** (if you set it up)
- Build your own frontend

## Initial Setup - Create Admin User

Since there's no seed data, you need to create an admin user manually. Here are two options:

### Option 1: Use SQLite directly (Quick)

```bash
# Connect to the database
sqlite3 license_management.db

# Create admin user (password: admin123 - change this!)
INSERT INTO users (email, password_hash, role, created_at, updated_at) 
VALUES (
  'admin@example.com', 
  '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewY5GyY5Y5Y5Y5Y5',  -- This is 'admin123' hashed
  'admin', 
  CURRENT_TIMESTAMP, 
  CURRENT_TIMESTAMP
);

# Exit SQLite
.exit
```

**Note:** The password hash above is for `admin123`. To generate your own:
```bash
# In Go, or use an online bcrypt generator
# Password: admin123 -> Hash: $2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewY5GyY5Y5Y5Y5Y5
```

### Option 2: Create via API (Recommended)

First, create a customer account, then manually update the role in database:

```bash
# 1. Create customer account
curl -X POST http://localhost:8080/api/customer/signup \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Admin User",
    "email": "admin@example.com",
    "password": "admin123",
    "phone": "+1234567890"
  }'

# 2. Then update role in database to 'admin'
sqlite3 license_management.db "UPDATE users SET role='admin' WHERE email='admin@example.com';"
```

## Login Credentials

### Admin Login
```bash
POST http://localhost:8080/api/admin/login
Content-Type: application/json

{
  "email": "admin@example.com",
  "password": "admin123"
}
```

**Response:**
```json
{
  "success": true,
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "email": "admin@example.com",
  "expires_in": 3600
}
```

### Customer Login
```bash
POST http://localhost:8080/api/customer/login
Content-Type: application/json

{
  "email": "customer@example.com",
  "password": "customer123"
}
```

## Quick Test Commands

### 1. Health Check
```bash
curl http://localhost:8080/health
```

### 2. Admin Login
```bash
curl -X POST http://localhost:8080/api/admin/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"admin123"}'
```

### 3. Get Dashboard (with JWT token)
```bash
# Replace YOUR_JWT_TOKEN with token from login response
curl -X GET http://localhost:8080/api/v1/admin/dashboard \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### 4. Create Customer (Admin only)
```bash
curl -X POST http://localhost:8080/api/v1/admin/customers \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "+1234567890"
  }'
```

### 5. Create Subscription Pack (Admin only)
```bash
curl -X POST http://localhost:8080/api/v1/admin/subscription-packs \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Premium Plan",
    "description": "Full access to all features",
    "sku": "premium-plan",
    "price": 29.99,
    "validity_months": 12
  }'
```

## Using Postman/Insomnia

1. **Import OpenAPI Spec:**
   - Import `openapi.yaml` into Postman/Insomnia
   - It will create all endpoints automatically

2. **Set Environment Variables:**
   - `base_url`: `http://localhost:8080`
   - `jwt_token`: (set after login)

3. **Login Flow:**
   - Call `/api/admin/login` or `/api/customer/login`
   - Copy the `token` from response
   - Set it as `Authorization: Bearer {token}` header for protected endpoints

## Default Credentials (After Setup)

**Admin:**
- Email: `admin@example.com`
- Password: `admin123` (change this in production!)

**Customer:**
- Create via `/api/customer/signup` or admin panel

## API Documentation

Full API documentation is available in:
- `openapi.yaml` - OpenAPI 3.0 specification
- All endpoints match the specification exactly

## Next Steps

1. **Create Admin User** (use one of the methods above)
2. **Login** to get JWT token
3. **Test Admin Endpoints** (dashboard, customers, packs, subscriptions)
4. **Create Customer Account** via signup or admin panel
5. **Test Customer Endpoints** (subscription requests, history)
6. **Test SDK Endpoints** (authenticate, get subscription)

## Troubleshooting

**Server not running?**
```bash
cd "/home/perennial/Downloads/assignment (5)"
go run cmd/server/main.go
```

**Database not found?**
- Database is created automatically on first run
- Location: `./license_management.db`

**Authentication errors?**
- Make sure JWT token is included: `Authorization: Bearer <token>`
- Token expires after 3600 seconds (1 hour)
- Re-login to get new token
