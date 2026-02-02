package dto

// SubscriptionRequest represents subscription request
type SubscriptionRequest struct {
	SKU string `json:"sku" binding:"required"`
}

// SubscriptionPackSKURequest represents subscription request by SKU (SDK)
type SubscriptionPackSKURequest struct {
	PackSKU string `json:"pack_sku" binding:"required"`
}

// AssignSubscriptionRequest represents subscription assignment request
type AssignSubscriptionRequest struct {
	PackID int64 `json:"pack_id" binding:"required"`
}

// SubscriptionResponse represents subscription response
type SubscriptionResponse struct {
	ID            int64   `json:"id"`
	CustomerID    int64   `json:"customer_id,omitempty"`
	PackID        int64   `json:"pack_id,omitempty"`
	Status        string  `json:"status"`
	PackName      string  `json:"pack_name,omitempty"`
	PackSKU       string  `json:"pack_sku,omitempty"`
	Price         float64 `json:"price,omitempty"`
	ValidityMonths int    `json:"validity_months,omitempty"`
	RequestedAt   string  `json:"requested_at,omitempty"`
	ApprovedAt    string  `json:"approved_at,omitempty"`
	AssignedAt    string  `json:"assigned_at,omitempty"`
	ExpiresAt     string  `json:"expires_at,omitempty"`
	DeactivatedAt string  `json:"deactivated_at,omitempty"`
	IsValid       bool    `json:"is_valid,omitempty"`
	CreatedAt     string  `json:"created_at,omitempty"`
	UpdatedAt     string  `json:"updated_at,omitempty"`
}

// CustomerSubscriptionResponse represents customer subscription response
type CustomerSubscriptionResponse struct {
	Success      bool                `json:"success"`
	Subscription *SubscriptionDetail `json:"subscription,omitempty"`
}

// SubscriptionDetail represents detailed subscription information
type SubscriptionDetail struct {
	ID            int64   `json:"id"`
	Pack          PackInfo `json:"pack"`
	Status        string  `json:"status"`
	AssignedAt    string  `json:"assigned_at"`
	ExpiresAt     string  `json:"expires_at"`
	IsValid       bool    `json:"is_valid"`
}

// PackInfo represents pack information in subscription
type PackInfo struct {
	Name          string  `json:"name"`
	SKU           string  `json:"sku"`
	Price         float64 `json:"price"`
	ValidityMonths int    `json:"validity_months"`
}

// SubscriptionHistoryResponse represents subscription history response
type SubscriptionHistoryResponse struct {
	Success  bool                  `json:"success"`
	History  []SubscriptionHistory `json:"history"`
	Pagination PaginationInfo      `json:"pagination"`
}

// SubscriptionHistory represents subscription history item
type SubscriptionHistory struct {
	ID         int64  `json:"id"`
	PackName   string `json:"pack_name"`
	Status     string `json:"status"`
	AssignedAt string `json:"assigned_at"`
	ExpiresAt  string `json:"expires_at"`
}

// PaginationInfo represents pagination information
type PaginationInfo struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

// DashboardResponse represents dashboard response
type DashboardResponse struct {
	Success bool           `json:"success"`
	Data    DashboardData  `json:"data"`
}

// DashboardData represents dashboard data
type DashboardData struct {
	TotalCustomers      int                `json:"total_customers"`
	ActiveSubscriptions int                `json:"active_subscriptions"`
	PendingRequests     int                `json:"pending_requests"`
	TotalRevenue        float64            `json:"total_revenue"`
	RecentActivities    []RecentActivity   `json:"recent_activities"`
}

// RecentActivity represents recent activity
type RecentActivity struct {
	Type      string `json:"type"`
	Customer  string `json:"customer"`
	Pack      string `json:"pack"`
	Timestamp string `json:"timestamp"`
}

// SubscriptionCreateResponse represents subscription creation response
type SubscriptionCreateResponse struct {
	Success      bool                `json:"success"`
	Message      string              `json:"message"`
	Subscription *SubscriptionResponse `json:"subscription"`
}

// DeactivateResponse represents subscription deactivation response
type DeactivateResponse struct {
	Success       bool   `json:"success"`
	Message       string `json:"message"`
	DeactivatedAt string `json:"deactivated_at"`
}
