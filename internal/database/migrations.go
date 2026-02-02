package database

import (
	"embed"
	"license-management-system/internal/utils"
	"strings"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// RunMigrations runs all migration files
func RunMigrations() error {
	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return utils.WrapError(err, "MIGRATION_ERROR", "Failed to read migrations", 500)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		migrationSQL, err := migrationsFS.ReadFile("migrations/" + entry.Name())
		if err != nil {
			return utils.WrapError(err, "MIGRATION_ERROR", "Failed to read migration file", 500)
		}

		// Execute migration
		if _, err := DB.Exec(string(migrationSQL)); err != nil {
			return utils.WrapError(err, "MIGRATION_ERROR", "Failed to execute migration: "+entry.Name(), 500)
		}
	}

	return nil
}
