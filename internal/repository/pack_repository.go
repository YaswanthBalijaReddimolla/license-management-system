package repository

import (
	"context"
	"database/sql"
	"license-management-system/internal/database"
	"license-management-system/internal/domain"
	"time"
)

type packRepository struct{}

// NewSubscriptionPackRepository creates a new subscription pack repository
func NewSubscriptionPackRepository() SubscriptionPackRepository {
	return &packRepository{}
}

func (r *packRepository) Create(ctx context.Context, pack *domain.SubscriptionPack) error {
	query := `
		INSERT INTO subscription_packs (name, description, sku, price, validity_months, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	result, err := database.DB.ExecContext(ctx, query,
		pack.Name, pack.Description, pack.SKU, pack.Price, pack.ValidityMonths, time.Now(), time.Now())
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	pack.ID = id
	return nil
}

func (r *packRepository) GetByID(ctx context.Context, id int64) (*domain.SubscriptionPack, error) {
	query := `
		SELECT id, name, description, sku, price, validity_months, created_at, updated_at, deleted_at
		FROM subscription_packs
		WHERE id = ? AND deleted_at IS NULL
	`
	pack := &domain.SubscriptionPack{}
	var createdAt, updatedAt string
	var deletedAt sql.NullString

	err := database.DB.QueryRowContext(ctx, query, id).Scan(
		&pack.ID, &pack.Name, &pack.Description, &pack.SKU, &pack.Price,
		&pack.ValidityMonths, &createdAt, &updatedAt, &deletedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	pack.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
	pack.UpdatedAt, _ = time.Parse("2006-01-02 15:04:05", updatedAt)
	if deletedAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", deletedAt.String)
		pack.DeletedAt = &t
	}
	return pack, nil
}

func (r *packRepository) GetBySKU(ctx context.Context, sku string) (*domain.SubscriptionPack, error) {
	query := `
		SELECT id, name, description, sku, price, validity_months, created_at, updated_at, deleted_at
		FROM subscription_packs
		WHERE sku = ? AND deleted_at IS NULL
	`
	pack := &domain.SubscriptionPack{}
	var createdAt, updatedAt string
	var deletedAt sql.NullString

	err := database.DB.QueryRowContext(ctx, query, sku).Scan(
		&pack.ID, &pack.Name, &pack.Description, &pack.SKU, &pack.Price,
		&pack.ValidityMonths, &createdAt, &updatedAt, &deletedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	pack.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
	pack.UpdatedAt, _ = time.Parse("2006-01-02 15:04:05", updatedAt)
	if deletedAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", deletedAt.String)
		pack.DeletedAt = &t
	}
	return pack, nil
}

func (r *packRepository) Update(ctx context.Context, pack *domain.SubscriptionPack) error {
	query := `
		UPDATE subscription_packs
		SET name = ?, description = ?, sku = ?, price = ?, validity_months = ?, updated_at = ?
		WHERE id = ?
	`
	_, err := database.DB.ExecContext(ctx, query,
		pack.Name, pack.Description, pack.SKU, pack.Price, pack.ValidityMonths, time.Now(), pack.ID)
	return err
}

func (r *packRepository) Delete(ctx context.Context, id int64) error {
	query := `UPDATE subscription_packs SET deleted_at = ? WHERE id = ?`
	_, err := database.DB.ExecContext(ctx, query, time.Now(), id)
	return err
}

func (r *packRepository) List(ctx context.Context, page, limit int) ([]*domain.SubscriptionPack, int, error) {
	offset := (page - 1) * limit
	var packs []*domain.SubscriptionPack
	var total int

	// Count total
	countQuery := "SELECT COUNT(*) FROM subscription_packs WHERE deleted_at IS NULL"
	err := database.DB.QueryRowContext(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get packs
	query := `
		SELECT id, name, description, sku, price, validity_months, created_at, updated_at, deleted_at
		FROM subscription_packs
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := database.DB.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		pack := &domain.SubscriptionPack{}
		var createdAt, updatedAt string
		var deletedAt sql.NullString

		err := rows.Scan(&pack.ID, &pack.Name, &pack.Description, &pack.SKU, &pack.Price,
			&pack.ValidityMonths, &createdAt, &updatedAt, &deletedAt)
		if err != nil {
			return nil, 0, err
		}

		pack.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
		pack.UpdatedAt, _ = time.Parse("2006-01-02 15:04:05", updatedAt)
		if deletedAt.Valid {
			t, _ := time.Parse("2006-01-02 15:04:05", deletedAt.String)
			pack.DeletedAt = &t
		}

		packs = append(packs, pack)
	}

	return packs, total, nil
}
