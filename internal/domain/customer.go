package domain

import "time"

// Customer represents a customer in the system
type Customer struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

// IsDeleted checks if customer is soft deleted
func (c *Customer) IsDeleted() bool {
	return c.DeletedAt != nil
}
