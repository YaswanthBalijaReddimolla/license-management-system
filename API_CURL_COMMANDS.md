# Complete API cURL Commands Reference

## Base URL
```bash
BASE_URL="http://localhost:8080"
```

## Variables (Set these after login)
```bash
# After admin login, set:
ADMIN_TOKEN="your_jwt_token_here"

# After customer login, set:
CUSTOMER_TOKEN="your_jwt_token_here"

# After SDK login, set:
SDK_API_KEY="your_api_key_here"
```

---

## 1. Authentication APIs (No Auth Required)

### Admin Login
```bash
curl -X POST ${BASE_URL}/api/admin/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "password": "admin123"
  }'
```

### Customer Login
```bash
curl -X POST ${BASE_URL}/api/customer/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "customer@example.com",
    "password": "customer_password"
  }'
```

### Customer Signup
```bash
curl -X POST ${BASE_URL}/api/customer/signup \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "password123",
    "phone": "+1234567890"
  }'
```

### SDK Authentication
```bash
curl -X POST ${BASE_URL}/sdk/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "customer@example.com",
    "password": "customer_password"
  }'
```

### Health Check
```bash
curl -X GET ${BASE_URL}/health
```

---

## 2. Admin APIs (JWT Required)

### Get Dashboard
```bash
curl -X GET ${BASE_URL}/api/v1/admin/dashboard \
  -H "Authorization: Bearer ${ADMIN_TOKEN}"
```

### List Customers
```bash
# Basic list
curl -X GET "${BASE_URL}/api/v1/admin/customers?page=1&limit=10" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}"

# With search
curl -X GET "${BASE_URL}/api/v1/admin/customers?page=1&limit=10&search=john" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}"
```

### Create Customer
```bash
curl -X POST ${BASE_URL}/api/v1/admin/customers \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Jane Smith",
    "email": "jane@example.com",
    "phone": "+1987654321"
  }'
```

### Get Customer by ID
```bash
curl -X GET ${BASE_URL}/api/v1/admin/customers/1 \
  -H "Authorization: Bearer ${ADMIN_TOKEN}"
```

### Update Customer
```bash
curl -X PUT ${BASE_URL}/api/v1/admin/customers/1 \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Jane Smith Updated",
    "phone": "+1987654321"
  }'
```

### Delete Customer (Soft Delete)
```bash
curl -X DELETE ${BASE_URL}/api/v1/admin/customers/1 \
  -H "Authorization: Bearer ${ADMIN_TOKEN}"
```

### List Subscription Packs
```bash
curl -X GET "${BASE_URL}/api/v1/admin/subscription-packs?page=1&limit=10" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}"
```

### Create Subscription Pack
```bash
curl -X POST ${BASE_URL}/api/v1/admin/subscription-packs \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Premium Plan",
    "description": "Full access to all features",
    "sku": "premium-plan",
    "price": 29.99,
    "validity_months": 12
  }'
```

### Update Subscription Pack
```bash
curl -X PUT ${BASE_URL}/api/v1/admin/subscription-packs/1 \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Premium Plan Updated",
    "description": "Updated description",
    "sku": "premium-plan",
    "price": 39.99,
    "validity_months": 12
  }'
```

### Delete Subscription Pack (Soft Delete)
```bash
curl -X DELETE ${BASE_URL}/api/v1/admin/subscription-packs/1 \
  -H "Authorization: Bearer ${ADMIN_TOKEN}"
```

### List All Subscriptions
```bash
# All subscriptions
curl -X GET "${BASE_URL}/api/v1/admin/subscriptions?page=1&limit=10" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}"

# Filter by status
curl -X GET "${BASE_URL}/api/v1/admin/subscriptions?page=1&limit=10&status=requested" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}"

# Other status values: approved, active, inactive, expired
```

### Approve Subscription Request
```bash
curl -X POST ${BASE_URL}/api/v1/admin/subscriptions/1/approve \
  -H "Authorization: Bearer ${ADMIN_TOKEN}"
```

### Assign Subscription to Customer
```bash
curl -X POST ${BASE_URL}/api/v1/admin/customers/1/assign-subscription \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{
    "pack_id": 1
  }'
```

### Unassign Subscription
```bash
curl -X DELETE ${BASE_URL}/api/v1/admin/customers/1/subscription/1 \
  -H "Authorization: Bearer ${ADMIN_TOKEN}"
```

---

## 3. Customer APIs (JWT Required)

### Get Current Subscription
```bash
curl -X GET ${BASE_URL}/api/v1/customer/subscription \
  -H "Authorization: Bearer ${CUSTOMER_TOKEN}"
```

### Request New Subscription
```bash
curl -X POST ${BASE_URL}/api/v1/customer/subscription \
  -H "Authorization: Bearer ${CUSTOMER_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{
    "sku": "premium-plan"
  }'
```

### Deactivate Current Subscription
```bash
curl -X DELETE ${BASE_URL}/api/v1/customer/subscription \
  -H "Authorization: Bearer ${CUSTOMER_TOKEN}"
```

### Get Subscription History
```bash
# Default (descending order)
curl -X GET "${BASE_URL}/api/v1/customer/subscription-history?page=1&limit=10" \
  -H "Authorization: Bearer ${CUSTOMER_TOKEN}"

# Ascending order
curl -X GET "${BASE_URL}/api/v1/customer/subscription-history?page=1&limit=10&sort=asc" \
  -H "Authorization: Bearer ${CUSTOMER_TOKEN}"
```

---

## 4. SDK APIs (API Key Required)

### Get Current Subscription (SDK)
```bash
curl -X GET ${BASE_URL}/sdk/v1/subscription \
  -H "X-API-Key: ${SDK_API_KEY}"
```

### Request New Subscription (SDK)
```bash
curl -X POST ${BASE_URL}/sdk/v1/subscription \
  -H "X-API-Key: ${SDK_API_KEY}" \
  -H "Content-Type: application/json" \
  -d '{
    "pack_sku": "premium-plan"
  }'
```

### Deactivate Current Subscription (SDK)
```bash
curl -X DELETE ${BASE_URL}/sdk/v1/subscription \
  -H "X-API-Key: ${SDK_API_KEY}"
```

### Get Subscription History (SDK)
```bash
# Default (descending order)
curl -X GET "${BASE_URL}/sdk/v1/subscription-history?page=1&limit=10" \
  -H "X-API-Key: ${SDK_API_KEY}"

# Ascending order
curl -X GET "${BASE_URL}/sdk/v1/subscription-history?page=1&limit=10&sort=asc" \
  -H "X-API-Key: ${SDK_API_KEY}"
```

---

## Complete Workflow Examples

### Example 1: Admin Workflow
```bash
# 1. Login as admin
ADMIN_RESPONSE=$(curl -s -X POST ${BASE_URL}/api/admin/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"admin123"}')

# Extract token (requires jq or manual extraction)
ADMIN_TOKEN=$(echo $ADMIN_RESPONSE | jq -r '.data.token')

# 2. Get dashboard
curl -X GET ${BASE_URL}/api/v1/admin/dashboard \
  -H "Authorization: Bearer ${ADMIN_TOKEN}"

# 3. Create subscription pack
curl -X POST ${BASE_URL}/api/v1/admin/subscription-packs \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Basic Plan",
    "description": "Basic features",
    "sku": "basic-plan",
    "price": 9.99,
    "validity_months": 1
  }'

# 4. List customers
curl -X GET "${BASE_URL}/api/v1/admin/customers?page=1&limit=10" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}"

# 5. Assign subscription to customer
curl -X POST ${BASE_URL}/api/v1/admin/customers/1/assign-subscription \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{"pack_id": 1}'
```

### Example 2: Customer Workflow
```bash
# 1. Signup
curl -X POST ${BASE_URL}/api/customer/signup \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "password123",
    "phone": "+1234567890"
  }'

# 2. Login
CUSTOMER_RESPONSE=$(curl -s -X POST ${BASE_URL}/api/customer/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"password123"}')

CUSTOMER_TOKEN=$(echo $CUSTOMER_RESPONSE | jq -r '.data.token')

# 3. Request subscription
curl -X POST ${BASE_URL}/api/v1/customer/subscription \
  -H "Authorization: Bearer ${CUSTOMER_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{"sku": "premium-plan"}'

# 4. Check subscription status
curl -X GET ${BASE_URL}/api/v1/customer/subscription \
  -H "Authorization: Bearer ${CUSTOMER_TOKEN}"

# 5. View history
curl -X GET "${BASE_URL}/api/v1/customer/subscription-history?page=1&limit=10" \
  -H "Authorization: Bearer ${CUSTOMER_TOKEN}"
```

### Example 3: SDK Workflow
```bash
# 1. SDK Authentication
SDK_RESPONSE=$(curl -s -X POST ${BASE_URL}/sdk/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"password123"}')

SDK_API_KEY=$(echo $SDK_RESPONSE | jq -r '.data.api_key')

# 2. Get current subscription
curl -X GET ${BASE_URL}/sdk/v1/subscription \
  -H "X-API-Key: ${SDK_API_KEY}"

# 3. Request subscription
curl -X POST ${BASE_URL}/sdk/v1/subscription \
  -H "X-API-Key: ${SDK_API_KEY}" \
  -H "Content-Type: application/json" \
  -d '{"pack_sku": "premium-plan"}'

# 4. Get history
curl -X GET "${BASE_URL}/sdk/v1/subscription-history?page=1&limit=10" \
  -H "X-API-Key: ${SDK_API_KEY}"
```

---

## Helper Script

Save this as `test_api.sh`:

```bash
#!/bin/bash

BASE_URL="http://localhost:8080"

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}=== Testing License Management API ===${NC}\n"

# 1. Health Check
echo -e "${GREEN}1. Health Check${NC}"
curl -s ${BASE_URL}/health | jq .
echo -e "\n"

# 2. Admin Login
echo -e "${GREEN}2. Admin Login${NC}"
ADMIN_RESPONSE=$(curl -s -X POST ${BASE_URL}/api/admin/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"admin123"}')
echo $ADMIN_RESPONSE | jq .

ADMIN_TOKEN=$(echo $ADMIN_RESPONSE | jq -r '.data.token // .token // empty')
if [ -z "$ADMIN_TOKEN" ]; then
  echo "Failed to get admin token"
  exit 1
fi
echo -e "\n"

# 3. Get Dashboard
echo -e "${GREEN}3. Get Dashboard${NC}"
curl -s -X GET ${BASE_URL}/api/v1/admin/dashboard \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" | jq .
echo -e "\n"

# 4. List Customers
echo -e "${GREEN}4. List Customers${NC}"
curl -s -X GET "${BASE_URL}/api/v1/admin/customers?page=1&limit=10" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" | jq .
echo -e "\n"

# 5. List Subscription Packs
echo -e "${GREEN}5. List Subscription Packs${NC}"
curl -s -X GET "${BASE_URL}/api/v1/admin/subscription-packs?page=1&limit=10" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" | jq .
echo -e "\n"

echo -e "${BLUE}=== Test Complete ===${NC}"
```

Make it executable:
```bash
chmod +x test_api.sh
./test_api.sh
```

---

## Notes

1. **Replace Variables**: Replace `${ADMIN_TOKEN}`, `${CUSTOMER_TOKEN}`, and `${SDK_API_KEY}` with actual values from login responses.

2. **JSON Parsing**: For better output, pipe to `jq`:
   ```bash
   curl ... | jq .
   ```

3. **Error Handling**: Check HTTP status codes:
   ```bash
   curl -w "\nHTTP Status: %{http_code}\n" ...
   ```

4. **Pretty Print**: Use `jq` for formatted JSON:
   ```bash
   curl ... | jq .
   ```

5. **Save Responses**: Save tokens to variables:
   ```bash
   TOKEN=$(curl -s ... | jq -r '.data.token')
   ```

6. **Default Credentials**:
   - Admin: `admin@example.com` / `admin123`
   - Customer: Create via signup or admin panel

---

## All Endpoints Summary

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | `/api/admin/login` | None | Admin login |
| POST | `/api/customer/login` | None | Customer login |
| POST | `/api/customer/signup` | None | Customer signup |
| POST | `/sdk/auth/login` | None | SDK authentication |
| GET | `/health` | None | Health check |
| GET | `/api/v1/admin/dashboard` | JWT | Admin dashboard |
| GET | `/api/v1/admin/customers` | JWT | List customers |
| POST | `/api/v1/admin/customers` | JWT | Create customer |
| GET | `/api/v1/admin/customers/:id` | JWT | Get customer |
| PUT | `/api/v1/admin/customers/:id` | JWT | Update customer |
| DELETE | `/api/v1/admin/customers/:id` | JWT | Delete customer |
| GET | `/api/v1/admin/subscription-packs` | JWT | List packs |
| POST | `/api/v1/admin/subscription-packs` | JWT | Create pack |
| PUT | `/api/v1/admin/subscription-packs/:id` | JWT | Update pack |
| DELETE | `/api/v1/admin/subscription-packs/:id` | JWT | Delete pack |
| GET | `/api/v1/admin/subscriptions` | JWT | List subscriptions |
| POST | `/api/v1/admin/subscriptions/:id/approve` | JWT | Approve subscription |
| POST | `/api/v1/admin/customers/:id/assign-subscription` | JWT | Assign subscription |
| DELETE | `/api/v1/admin/customers/:id/subscription/:sub_id` | JWT | Unassign subscription |
| GET | `/api/v1/customer/subscription` | JWT | Get subscription |
| POST | `/api/v1/customer/subscription` | JWT | Request subscription |
| DELETE | `/api/v1/customer/subscription` | JWT | Deactivate subscription |
| GET | `/api/v1/customer/subscription-history` | JWT | Subscription history |
| GET | `/sdk/v1/subscription` | API Key | Get subscription (SDK) |
| POST | `/sdk/v1/subscription` | API Key | Request subscription (SDK) |
| DELETE | `/sdk/v1/subscription` | API Key | Deactivate subscription (SDK) |
| GET | `/sdk/v1/subscription-history` | API Key | Subscription history (SDK) |
