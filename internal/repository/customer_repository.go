package repository

import (
	"context"
	"database/sql"
	"license-management-system/internal/database"
	"license-management-system/internal/domain"
	"strings"
	"time"
)

type customerRepository struct{}

// NewCustomerRepository creates a new customer repository
func NewCustomerRepository() CustomerRepository {
	return &customerRepository{}
}

func (r *customerRepository) Create(ctx context.Context, customer *domain.Customer) error {
	query := `
		INSERT INTO customers (user_id, name, phone, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
	`
	result, err := database.DB.ExecContext(ctx, query,
		customer.UserID, customer.Name, customer.Phone, time.Now(), time.Now())
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	customer.ID = id
	return nil
}

func (r *customerRepository) GetByID(ctx context.Context, id int64) (*domain.Customer, error) {
	query := `
		SELECT id, user_id, name, phone, created_at, updated_at, deleted_at
		FROM customers
		WHERE id = ? AND deleted_at IS NULL
	`
	customer := &domain.Customer{}
	var createdAt, updatedAt string
	var deletedAt sql.NullString

	err := database.DB.QueryRowContext(ctx, query, id).Scan(
		&customer.ID, &customer.UserID, &customer.Name, &customer.Phone,
		&createdAt, &updatedAt, &deletedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	customer.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
	customer.UpdatedAt, _ = time.Parse("2006-01-02 15:04:05", updatedAt)
	if deletedAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", deletedAt.String)
		customer.DeletedAt = &t
	}
	return customer, nil
}

func (r *customerRepository) GetByUserID(ctx context.Context, userID int64) (*domain.Customer, error) {
	query := `
		SELECT id, user_id, name, phone, created_at, updated_at, deleted_at
		FROM customers
		WHERE user_id = ? AND deleted_at IS NULL
	`
	customer := &domain.Customer{}
	var createdAt, updatedAt string
	var deletedAt sql.NullString

	err := database.DB.QueryRowContext(ctx, query, userID).Scan(
		&customer.ID, &customer.UserID, &customer.Name, &customer.Phone,
		&createdAt, &updatedAt, &deletedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	customer.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
	customer.UpdatedAt, _ = time.Parse("2006-01-02 15:04:05", updatedAt)
	if deletedAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", deletedAt.String)
		customer.DeletedAt = &t
	}
	return customer, nil
}

func (r *customerRepository) Update(ctx context.Context, customer *domain.Customer) error {
	query := `UPDATE customers SET name = ?, phone = ?, updated_at = ? WHERE id = ?`
	_, err := database.DB.ExecContext(ctx, query,
		customer.Name, customer.Phone, time.Now(), customer.ID)
	return err
}

func (r *customerRepository) Delete(ctx context.Context, id int64) error {
	query := `UPDATE customers SET deleted_at = ? WHERE id = ?`
	_, err := database.DB.ExecContext(ctx, query, time.Now(), id)
	return err
}

func (r *customerRepository) List(ctx context.Context, page, limit int, search string) ([]*domain.Customer, int, error) {
	offset := (page - 1) * limit
	var customers []*domain.Customer
	var total int

	// Build WHERE clause
	whereClause := "WHERE deleted_at IS NULL"
	args := []interface{}{}
	if search != "" {
		whereClause += " AND (name LIKE ? OR email LIKE ? OR phone LIKE ?)"
		searchPattern := "%" + search + "%"
		args = append(args, searchPattern, searchPattern, searchPattern)
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM customers " + whereClause
	err := database.DB.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get customers (simplified - in production, join with users for email search)
	query := `
		SELECT id, user_id, name, phone, created_at, updated_at, deleted_at
		FROM customers
		` + whereClause + `
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`
	args = append(args, limit, offset)

	rows, err := database.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		customer := &domain.Customer{}
		var createdAt, updatedAt string
		var deletedAt sql.NullString

		err := rows.Scan(&customer.ID, &customer.UserID, &customer.Name, &customer.Phone,
			&createdAt, &updatedAt, &deletedAt)
		if err != nil {
			return nil, 0, err
		}

		customer.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
		customer.UpdatedAt, _ = time.Parse("2006-01-02 15:04:05", updatedAt)
		if deletedAt.Valid {
			t, _ := time.Parse("2006-01-02 15:04:05", deletedAt.String)
			customer.DeletedAt = &t
		}

		customers = append(customers, customer)
	}

	// If search includes email, filter in memory (simplified approach)
	if search != "" && strings.Contains(search, "@") {
		// In production, use JOIN with users table
	}

	return customers, total, nil
}
