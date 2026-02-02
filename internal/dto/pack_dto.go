package dto

// SubscriptionPackCreateRequest represents pack creation request
type SubscriptionPackCreateRequest struct {
	Name          string  `json:"name" binding:"required,min=2"`
	Description   string  `json:"description" binding:"required"`
	SKU           string  `json:"sku" binding:"required,min=2"`
	Price         float64 `json:"price" binding:"required,gt=0"`
	ValidityMonths int    `json:"validity_months" binding:"required,min=1,max=12"`
}

// SubscriptionPackUpdateRequest represents pack update request
type SubscriptionPackUpdateRequest struct {
	Name          string  `json:"name,omitempty"`
	Description   string  `json:"description,omitempty"`
	SKU           string  `json:"sku,omitempty"`
	Price         float64 `json:"price,omitempty"`
	ValidityMonths int    `json:"validity_months,omitempty"`
}

// SubscriptionPackResponse represents pack response
type SubscriptionPackResponse struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	SKU           string  `json:"sku"`
	Price         float64 `json:"price"`
	ValidityMonths int    `json:"validity_months"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}
