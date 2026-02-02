package repository

import (
	"context"
	"database/sql"
	"license-management-system/internal/database"
	"license-management-system/internal/domain"
	"strings"
	"time"
)

type subscriptionRepository struct{}

// NewSubscriptionRepository creates a new subscription repository
func NewSubscriptionRepository() SubscriptionRepository {
	return &subscriptionRepository{}
}

func (r *subscriptionRepository) Create(ctx context.Context, subscription *domain.Subscription) error {
	query := `
		INSERT INTO subscriptions (
			customer_id, pack_id, status, requested_at, approved_at, 
			assigned_at, expires_at, deactivated_at, created_at, updated_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	now := time.Now()
	result, err := database.DB.ExecContext(ctx, query,
		subscription.CustomerID, subscription.PackID, subscription.Status,
		subscription.RequestedAt, subscription.ApprovedAt,
		subscription.AssignedAt, subscription.ExpiresAt, subscription.DeactivatedAt,
		now, now)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	subscription.ID = id
	subscription.CreatedAt = now
	subscription.UpdatedAt = now
	return nil
}

func (r *subscriptionRepository) GetByID(ctx context.Context, id int64) (*domain.Subscription, error) {
	query := `
		SELECT s.id, s.customer_id, s.pack_id, s.status,
		       s.requested_at, s.approved_at, s.assigned_at, s.expires_at, s.deactivated_at,
		       s.created_at, s.updated_at,
		       sp.name, sp.sku, sp.price, sp.validity_months
		FROM subscriptions s
		JOIN subscription_packs sp ON s.pack_id = sp.id
		WHERE s.id = ?
	`
	subscription := &domain.Subscription{}
	var requestedAt, approvedAt, assignedAt, expiresAt, deactivatedAt sql.NullString
	var createdAt, updatedAt string

	err := database.DB.QueryRowContext(ctx, query, id).Scan(
		&subscription.ID, &subscription.CustomerID, &subscription.PackID, &subscription.Status,
		&requestedAt, &approvedAt, &assignedAt, &expiresAt, &deactivatedAt,
		&createdAt, &updatedAt,
		&subscription.PackName, &subscription.PackSKU, &subscription.Price, &subscription.ValidityMonths)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	subscription.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
	subscription.UpdatedAt, _ = time.Parse("2006-01-02 15:04:05", updatedAt)
	if requestedAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", requestedAt.String)
		subscription.RequestedAt = &t
	}
	if approvedAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", approvedAt.String)
		subscription.ApprovedAt = &t
	}
	if assignedAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", assignedAt.String)
		subscription.AssignedAt = &t
	}
	if expiresAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", expiresAt.String)
		subscription.ExpiresAt = &t
	}
	if deactivatedAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", deactivatedAt.String)
		subscription.DeactivatedAt = &t
	}

	return subscription, nil
}

func (r *subscriptionRepository) GetActiveByCustomerID(ctx context.Context, customerID int64) (*domain.Subscription, error) {
	query := `
		SELECT s.id, s.customer_id, s.pack_id, s.status,
		       s.requested_at, s.approved_at, s.assigned_at, s.expires_at, s.deactivated_at,
		       s.created_at, s.updated_at,
		       sp.name, sp.sku, sp.price, sp.validity_months
		FROM subscriptions s
		JOIN subscription_packs sp ON s.pack_id = sp.id
		WHERE s.customer_id = ? AND s.status = 'active'
		ORDER BY s.assigned_at DESC
		LIMIT 1
	`
	subscription := &domain.Subscription{}
	var requestedAt, approvedAt, assignedAt, expiresAt, deactivatedAt sql.NullString
	var createdAt, updatedAt string

	err := database.DB.QueryRowContext(ctx, query, customerID).Scan(
		&subscription.ID, &subscription.CustomerID, &subscription.PackID, &subscription.Status,
		&requestedAt, &approvedAt, &assignedAt, &expiresAt, &deactivatedAt,
		&createdAt, &updatedAt,
		&subscription.PackName, &subscription.PackSKU, &subscription.Price, &subscription.ValidityMonths)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	subscription.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
	subscription.UpdatedAt, _ = time.Parse("2006-01-02 15:04:05", updatedAt)
	if requestedAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", requestedAt.String)
		subscription.RequestedAt = &t
	}
	if approvedAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", approvedAt.String)
		subscription.ApprovedAt = &t
	}
	if assignedAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", assignedAt.String)
		subscription.AssignedAt = &t
	}
	if expiresAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", expiresAt.String)
		subscription.ExpiresAt = &t
	}
	if deactivatedAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", deactivatedAt.String)
		subscription.DeactivatedAt = &t
	}

	return subscription, nil
}

func (r *subscriptionRepository) Update(ctx context.Context, subscription *domain.Subscription) error {
	query := `
		UPDATE subscriptions
		SET status = ?, approved_at = ?, assigned_at = ?, expires_at = ?, deactivated_at = ?, updated_at = ?
		WHERE id = ?
	`
	_, err := database.DB.ExecContext(ctx, query,
		subscription.Status, subscription.ApprovedAt, subscription.AssignedAt,
		subscription.ExpiresAt, subscription.DeactivatedAt, time.Now(), subscription.ID)
	return err
}

func (r *subscriptionRepository) ListByCustomerID(ctx context.Context, customerID int64, page, limit int, sort string) ([]*domain.Subscription, int, error) {
	offset := (page - 1) * limit
	var subscriptions []*domain.Subscription
	var total int

	// Count total
	countQuery := "SELECT COUNT(*) FROM subscriptions WHERE customer_id = ?"
	err := database.DB.QueryRowContext(ctx, countQuery, customerID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Determine sort order
	orderBy := "ORDER BY s.created_at DESC"
	if strings.ToLower(sort) == "asc" {
		orderBy = "ORDER BY s.created_at ASC"
	}

	// Get subscriptions
	query := `
		SELECT s.id, s.customer_id, s.pack_id, s.status,
		       s.requested_at, s.approved_at, s.assigned_at, s.expires_at, s.deactivated_at,
		       s.created_at, s.updated_at,
		       sp.name, sp.sku, sp.price, sp.validity_months
		FROM subscriptions s
		JOIN subscription_packs sp ON s.pack_id = sp.id
		WHERE s.customer_id = ?
		` + orderBy + `
		LIMIT ? OFFSET ?
	`

	rows, err := database.DB.QueryContext(ctx, query, customerID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		subscription := &domain.Subscription{}
		var requestedAt, approvedAt, assignedAt, expiresAt, deactivatedAt sql.NullString
		var createdAt, updatedAt string

		err := rows.Scan(
			&subscription.ID, &subscription.CustomerID, &subscription.PackID, &subscription.Status,
			&requestedAt, &approvedAt, &assignedAt, &expiresAt, &deactivatedAt,
			&createdAt, &updatedAt,
			&subscription.PackName, &subscription.PackSKU, &subscription.Price, &subscription.ValidityMonths)
		if err != nil {
			return nil, 0, err
		}

		subscription.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
		subscription.UpdatedAt, _ = time.Parse("2006-01-02 15:04:05", updatedAt)
		if requestedAt.Valid {
			t, _ := time.Parse("2006-01-02 15:04:05", requestedAt.String)
			subscription.RequestedAt = &t
		}
		if approvedAt.Valid {
			t, _ := time.Parse("2006-01-02 15:04:05", approvedAt.String)
			subscription.ApprovedAt = &t
		}
		if assignedAt.Valid {
			t, _ := time.Parse("2006-01-02 15:04:05", assignedAt.String)
			subscription.AssignedAt = &t
		}
		if expiresAt.Valid {
			t, _ := time.Parse("2006-01-02 15:04:05", expiresAt.String)
			subscription.ExpiresAt = &t
		}
		if deactivatedAt.Valid {
			t, _ := time.Parse("2006-01-02 15:04:05", deactivatedAt.String)
			subscription.DeactivatedAt = &t
		}

		subscriptions = append(subscriptions, subscription)
	}

	return subscriptions, total, nil
}

func (r *subscriptionRepository) List(ctx context.Context, page, limit int, status *domain.SubscriptionStatus) ([]*domain.Subscription, int, error) {
	offset := (page - 1) * limit
	var subscriptions []*domain.Subscription
	var total int

	// Build WHERE clause
	whereClause := "WHERE 1=1"
	args := []interface{}{}
	if status != nil {
		whereClause += " AND s.status = ?"
		args = append(args, *status)
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM subscriptions s " + whereClause
	err := database.DB.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get subscriptions
	query := `
		SELECT s.id, s.customer_id, s.pack_id, s.status,
		       s.requested_at, s.approved_at, s.assigned_at, s.expires_at, s.deactivated_at,
		       s.created_at, s.updated_at,
		       sp.name, sp.sku, sp.price, sp.validity_months
		FROM subscriptions s
		JOIN subscription_packs sp ON s.pack_id = sp.id
		` + whereClause + `
		ORDER BY s.created_at DESC
		LIMIT ? OFFSET ?
	`
	args = append(args, limit, offset)

	rows, err := database.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		subscription := &domain.Subscription{}
		var requestedAt, approvedAt, assignedAt, expiresAt, deactivatedAt sql.NullString
		var createdAt, updatedAt string

		err := rows.Scan(
			&subscription.ID, &subscription.CustomerID, &subscription.PackID, &subscription.Status,
			&requestedAt, &approvedAt, &assignedAt, &expiresAt, &deactivatedAt,
			&createdAt, &updatedAt,
			&subscription.PackName, &subscription.PackSKU, &subscription.Price, &subscription.ValidityMonths)
		if err != nil {
			return nil, 0, err
		}

		subscription.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
		subscription.UpdatedAt, _ = time.Parse("2006-01-02 15:04:05", updatedAt)
		if requestedAt.Valid {
			t, _ := time.Parse("2006-01-02 15:04:05", requestedAt.String)
			subscription.RequestedAt = &t
		}
		if approvedAt.Valid {
			t, _ := time.Parse("2006-01-02 15:04:05", approvedAt.String)
			subscription.ApprovedAt = &t
		}
		if assignedAt.Valid {
			t, _ := time.Parse("2006-01-02 15:04:05", assignedAt.String)
			subscription.AssignedAt = &t
		}
		if expiresAt.Valid {
			t, _ := time.Parse("2006-01-02 15:04:05", expiresAt.String)
			subscription.ExpiresAt = &t
		}
		if deactivatedAt.Valid {
			t, _ := time.Parse("2006-01-02 15:04:05", deactivatedAt.String)
			subscription.DeactivatedAt = &t
		}

		subscriptions = append(subscriptions, subscription)
	}

	return subscriptions, total, nil
}

func (r *subscriptionRepository) GetByCustomerAndStatus(ctx context.Context, customerID int64, status domain.SubscriptionStatus) (*domain.Subscription, error) {
	query := `
		SELECT s.id, s.customer_id, s.pack_id, s.status,
		       s.requested_at, s.approved_at, s.assigned_at, s.expires_at, s.deactivated_at,
		       s.created_at, s.updated_at,
		       sp.name, sp.sku, sp.price, sp.validity_months
		FROM subscriptions s
		JOIN subscription_packs sp ON s.pack_id = sp.id
		WHERE s.customer_id = ? AND s.status = ?
		ORDER BY s.created_at DESC
		LIMIT 1
	`
	subscription := &domain.Subscription{}
	var requestedAt, approvedAt, assignedAt, expiresAt, deactivatedAt sql.NullString
	var createdAt, updatedAt string

	err := database.DB.QueryRowContext(ctx, query, customerID, status).Scan(
		&subscription.ID, &subscription.CustomerID, &subscription.PackID, &subscription.Status,
		&requestedAt, &approvedAt, &assignedAt, &expiresAt, &deactivatedAt,
		&createdAt, &updatedAt,
		&subscription.PackName, &subscription.PackSKU, &subscription.Price, &subscription.ValidityMonths)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	subscription.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
	subscription.UpdatedAt, _ = time.Parse("2006-01-02 15:04:05", updatedAt)
	if requestedAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", requestedAt.String)
		subscription.RequestedAt = &t
	}
	if approvedAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", approvedAt.String)
		subscription.ApprovedAt = &t
	}
	if assignedAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", assignedAt.String)
		subscription.AssignedAt = &t
	}
	if expiresAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", expiresAt.String)
		subscription.ExpiresAt = &t
	}
	if deactivatedAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", deactivatedAt.String)
		subscription.DeactivatedAt = &t
	}

	return subscription, nil
}
