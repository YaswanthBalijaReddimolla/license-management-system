package domain

import "time"

// SDKAPIKey represents an API key for SDK authentication
type SDKAPIKey struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	APIKey     string    `json:"api_key"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// IsExpired checks if API key is expired
func (k *SDKAPIKey) IsExpired() bool {
	if k.ExpiresAt == nil {
		return false // No expiry means never expires
	}
	return time.Now().After(*k.ExpiresAt)
}
