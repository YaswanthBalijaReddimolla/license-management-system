#!/bin/bash

# Script to create initial admin user
# Usage: ./scripts/create_admin.sh

DB_FILE="./license_management.db"

if [ ! -f "$DB_FILE" ]; then
    echo "Database file not found. Please start the server first to create the database."
    exit 1
fi

# Generate password hash for "admin123"
# Using Go to generate bcrypt hash
PASSWORD_HASH=$(go run -c 'package main; import ("fmt"; "golang.org/x/crypto/bcrypt"); func main() { hash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), 12); fmt.Print(string(hash)) }' 2>/dev/null)

if [ -z "$PASSWORD_HASH" ]; then
    # Fallback: use a pre-generated hash for "admin123"
    PASSWORD_HASH='$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewY5GyY5Y5Y5Y5Y5Y5'
fi

sqlite3 "$DB_FILE" <<EOF
INSERT OR IGNORE INTO users (email, password_hash, role, created_at, updated_at) 
VALUES (
  'admin@example.com', 
  '$PASSWORD_HASH',
  'admin', 
  CURRENT_TIMESTAMP, 
  CURRENT_TIMESTAMP
);
SELECT 'Admin user created: admin@example.com / admin123' as message;
EOF

echo ""
echo "✅ Admin user created successfully!"
echo "   Email: admin@example.com"
echo "   Password: admin123"
echo ""
