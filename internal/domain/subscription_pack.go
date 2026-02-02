package domain

import "time"

// SubscriptionPack represents a subscription plan/pack
type SubscriptionPack struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	SKU           string    `json:"sku"`
	Price         float64   `json:"price"`
	ValidityMonths int      `json:"validity_months"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	DeletedAt     *time.Time `json:"deleted_at,omitempty"`
}

// IsDeleted checks if pack is soft deleted
func (p *SubscriptionPack) IsDeleted() bool {
	return p.DeletedAt != nil
}
