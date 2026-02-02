package database

import (
	"database/sql"
	"license-management-system/internal/config"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

// Init initializes the database connection and runs migrations
func Init() error {
	var err error

	// Ensure directory exists for SQLite
	if config.AppConfig.Database.Type == "sqlite3" {
		dbPath := config.AppConfig.Database.URL
		dir := filepath.Dir(dbPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	DB, err = sql.Open(config.AppConfig.Database.Type, config.AppConfig.Database.URL)
	if err != nil {
		return err
	}

	// Test connection
	if err = DB.Ping(); err != nil {
		return err
	}

	// Set connection pool settings
	DB.SetMaxOpenConns(25)
	DB.SetMaxIdleConns(5)

	// Run migrations
	if err = RunMigrations(); err != nil {
		return err
	}

	return nil
}

// Close closes the database connection
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
