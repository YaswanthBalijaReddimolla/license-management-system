package domain

import "time"

// SubscriptionStatus represents the status of a subscription
type SubscriptionStatus string

const (
	StatusRequested SubscriptionStatus = "requested"
	StatusApproved  SubscriptionStatus = "approved"
	StatusActive    SubscriptionStatus = "active"
	StatusInactive  SubscriptionStatus = "inactive"
	StatusExpired   SubscriptionStatus = "expired"
)

// Subscription represents a customer's subscription
type Subscription struct {
	ID            int64              `json:"id"`
	CustomerID    int64              `json:"customer_id"`
	PackID        int64              `json:"pack_id"`
	Status        SubscriptionStatus `json:"status"`
	PackName      string             `json:"pack_name,omitempty"`
	PackSKU       string             `json:"pack_sku,omitempty"`
	Price         float64            `json:"price,omitempty"`
	ValidityMonths int               `json:"validity_months,omitempty"`
	RequestedAt   *time.Time         `json:"requested_at,omitempty"`
	ApprovedAt    *time.Time         `json:"approved_at,omitempty"`
	AssignedAt    *time.Time         `json:"assigned_at,omitempty"`
	ExpiresAt     *time.Time         `json:"expires_at,omitempty"`
	DeactivatedAt *time.Time         `json:"deactivated_at,omitempty"`
	CreatedAt     time.Time          `json:"created_at"`
	UpdatedAt     time.Time          `json:"updated_at"`
}

// IsValid checks if subscription is currently valid (active and not expired)
func (s *Subscription) IsValid() bool {
	if s.Status != StatusActive {
		return false
	}
	if s.ExpiresAt == nil {
		return false
	}
	return time.Now().Before(*s.ExpiresAt)
}

// CanTransitionTo checks if subscription can transition to new status
func (s *Subscription) CanTransitionTo(newStatus SubscriptionStatus) bool {
	validTransitions := map[SubscriptionStatus][]SubscriptionStatus{
		StatusRequested: {StatusApproved, StatusInactive},
		StatusApproved:  {StatusActive, StatusInactive},
		StatusActive:    {StatusInactive, StatusExpired},
		StatusInactive:  {StatusActive}, // Can reactivate if within validity
		StatusExpired:   {},            // Expired cannot transition
	}

	allowed, exists := validTransitions[s.Status]
	if !exists {
		return false
	}

	for _, status := range allowed {
		if status == newStatus {
			return true
		}
	}
	return false
}
