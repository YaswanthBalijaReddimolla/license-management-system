package main

import (
	"database/sql"
	"license-management-system/internal/utils"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// Initialize database connection
	dbPath := "./license_management.db"
	if len(os.Args) > 1 {
		dbPath = os.Args[1]
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Check if admin already exists
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM users WHERE email = ? AND role = ?", "admin@example.com", "admin").Scan(&count)
	if err != nil {
		log.Fatalf("Failed to check existing admin: %v", err)
	}

	if count > 0 {
		log.Println("Admin user already exists!")
		return
	}

	// Hash password
	passwordHash, err := utils.HashPassword("admin123")
	if err != nil {
		log.Fatalf("Failed to hash password: %v", err)
	}

	// Create admin user
	_, err = db.Exec(`
		INSERT INTO users (email, password_hash, role, created_at, updated_at)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`, "admin@example.com", passwordHash, "admin")

	if err != nil {
		log.Fatalf("Failed to create admin user: %v", err)
	}

	log.Println("✅ Admin user created successfully!")
	log.Println("   Email: admin@example.com")
	log.Println("   Password: admin123")
}
