package repository

import (
	"context"
	"database/sql"
	"license-management-system/internal/database"
	"license-management-system/internal/domain"
	"time"
)

type sdkAPIKeyRepository struct{}

// NewSDKAPIKeyRepository creates a new SDK API key repository
func NewSDKAPIKeyRepository() SDKAPIKeyRepository {
	return &sdkAPIKeyRepository{}
}

func (r *sdkAPIKeyRepository) Create(ctx context.Context, key *domain.SDKAPIKey) error {
	query := `
		INSERT INTO sdk_api_keys (user_id, api_key, expires_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
	`
	result, err := database.DB.ExecContext(ctx, query,
		key.UserID, key.APIKey, key.ExpiresAt, time.Now(), time.Now())
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	key.ID = id
	return nil
}

func (r *sdkAPIKeyRepository) GetByAPIKey(ctx context.Context, apiKey string) (*domain.SDKAPIKey, error) {
	query := `
		SELECT id, user_id, api_key, expires_at, created_at, updated_at
		FROM sdk_api_keys
		WHERE api_key = ?
	`
	key := &domain.SDKAPIKey{}
	var expiresAt sql.NullString
	var createdAt, updatedAt string

	err := database.DB.QueryRowContext(ctx, query, apiKey).Scan(
		&key.ID, &key.UserID, &key.APIKey, &expiresAt, &createdAt, &updatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	key.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
	key.UpdatedAt, _ = time.Parse("2006-01-02 15:04:05", updatedAt)
	if expiresAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", expiresAt.String)
		key.ExpiresAt = &t
	}
	return key, nil
}

func (r *sdkAPIKeyRepository) GetByUserID(ctx context.Context, userID int64) (*domain.SDKAPIKey, error) {
	query := `
		SELECT id, user_id, api_key, expires_at, created_at, updated_at
		FROM sdk_api_keys
		WHERE user_id = ?
		ORDER BY created_at DESC
		LIMIT 1
	`
	key := &domain.SDKAPIKey{}
	var expiresAt sql.NullString
	var createdAt, updatedAt string

	err := database.DB.QueryRowContext(ctx, query, userID).Scan(
		&key.ID, &key.UserID, &key.APIKey, &expiresAt, &createdAt, &updatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	key.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
	key.UpdatedAt, _ = time.Parse("2006-01-02 15:04:05", updatedAt)
	if expiresAt.Valid {
		t, _ := time.Parse("2006-01-02 15:04:05", expiresAt.String)
		key.ExpiresAt = &t
	}
	return key, nil
}

func (r *sdkAPIKeyRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM sdk_api_keys WHERE id = ?`
	_, err := database.DB.ExecContext(ctx, query, id)
	return err
}

func (r *sdkAPIKeyRepository) DeleteByUserID(ctx context.Context, userID int64) error {
	query := `DELETE FROM sdk_api_keys WHERE user_id = ?`
	_, err := database.DB.ExecContext(ctx, query, userID)
	return err
}
