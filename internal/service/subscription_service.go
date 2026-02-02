package service

import (
	"context"
	"license-management-system/internal/domain"
	"license-management-system/internal/dto"
	"license-management-system/internal/repository"
	"license-management-system/internal/utils"
	"time"
)

type SubscriptionService struct {
	subscriptionRepo repository.SubscriptionRepository
	packRepo         repository.SubscriptionPackRepository
	customerRepo     repository.CustomerRepository
}

func NewSubscriptionService(
	subscriptionRepo repository.SubscriptionRepository,
	packRepo repository.SubscriptionPackRepository,
	customerRepo repository.CustomerRepository,
) *SubscriptionService {
	return &SubscriptionService{
		subscriptionRepo: subscriptionRepo,
		packRepo:         packRepo,
		customerRepo:     customerRepo,
	}
}

// RequestSubscription creates a subscription request
func (s *SubscriptionService) RequestSubscription(ctx context.Context, customerID int64, sku string) (*domain.Subscription, error) {
	// Check if customer has active subscription
	activeSub, err := s.subscriptionRepo.GetActiveByCustomerID(ctx, customerID)
	if err != nil {
		return nil, utils.WrapError(err, "REQUEST_ERROR", "Failed to check active subscription", 500)
	}

	if activeSub != nil && activeSub.IsValid() {
		return nil, utils.NewError("ACTIVE_SUBSCRIPTION_EXISTS", "Customer already has an active subscription", 409)
	}

	// Get pack by SKU
	pack, err := s.packRepo.GetBySKU(ctx, sku)
	if err != nil {
		return nil, utils.WrapError(err, "REQUEST_ERROR", "Failed to retrieve pack", 500)
	}

	if pack == nil {
		return nil, utils.NewError("PACK_NOT_FOUND", "Subscription pack not found", 404)
	}

	// Create subscription request
	now := time.Now()
	subscription := &domain.Subscription{
		CustomerID:  customerID,
		PackID:      pack.ID,
		Status:      domain.StatusRequested,
		RequestedAt: &now,
	}

	if err := s.subscriptionRepo.Create(ctx, subscription); err != nil {
		return nil, utils.WrapError(err, "REQUEST_ERROR", "Failed to create subscription request", 500)
	}

	return subscription, nil
}

// ApproveSubscription approves a subscription request
func (s *SubscriptionService) ApproveSubscription(ctx context.Context, subscriptionID int64) error {
	subscription, err := s.subscriptionRepo.GetByID(ctx, subscriptionID)
	if err != nil {
		return utils.WrapError(err, "APPROVE_ERROR", "Failed to retrieve subscription", 500)
	}

	if subscription == nil {
		return utils.ErrNotFound
	}

	if subscription.Status != domain.StatusRequested {
		return utils.NewError("INVALID_STATUS", "Only requested subscriptions can be approved", 400)
	}

	now := time.Now()
	subscription.Status = domain.StatusApproved
	subscription.ApprovedAt = &now

	if err := s.subscriptionRepo.Update(ctx, subscription); err != nil {
		return utils.WrapError(err, "APPROVE_ERROR", "Failed to approve subscription", 500)
	}

	return nil
}

// AssignSubscription directly assigns a subscription to a customer
func (s *SubscriptionService) AssignSubscription(ctx context.Context, customerID, packID int64) error {
	// Check if customer exists
	customer, err := s.customerRepo.GetByID(ctx, customerID)
	if err != nil {
		return utils.WrapError(err, "ASSIGN_ERROR", "Failed to retrieve customer", 500)
	}

	if customer == nil {
		return utils.ErrNotFound
	}

	// Check if pack exists
	pack, err := s.packRepo.GetByID(ctx, packID)
	if err != nil {
		return utils.WrapError(err, "ASSIGN_ERROR", "Failed to retrieve pack", 500)
	}

	if pack == nil {
		return utils.ErrNotFound
	}

	// Check for active subscription
	activeSub, err := s.subscriptionRepo.GetActiveByCustomerID(ctx, customerID)
	if err != nil {
		return utils.WrapError(err, "ASSIGN_ERROR", "Failed to check active subscription", 500)
	}

	if activeSub != nil && activeSub.IsValid() {
		return utils.NewError("ACTIVE_SUBSCRIPTION_EXISTS", "Customer already has an active subscription", 409)
	}

	// Deactivate any existing requested/approved subscriptions
	requestedSub, _ := s.subscriptionRepo.GetByCustomerAndStatus(ctx, customerID, domain.StatusRequested)
	if requestedSub != nil {
		requestedSub.Status = domain.StatusInactive
		_ = s.subscriptionRepo.Update(ctx, requestedSub)
	}

	approvedSub, _ := s.subscriptionRepo.GetByCustomerAndStatus(ctx, customerID, domain.StatusApproved)
	if approvedSub != nil {
		approvedSub.Status = domain.StatusInactive
		_ = s.subscriptionRepo.Update(ctx, approvedSub)
	}

	// Create and activate subscription
	now := time.Now()
	expiresAt := now.AddDate(0, pack.ValidityMonths, 0)

	subscription := &domain.Subscription{
		CustomerID:  customerID,
		PackID:      pack.ID,
		Status:      domain.StatusActive,
		RequestedAt: &now,
		ApprovedAt:  &now,
		AssignedAt:  &now,
		ExpiresAt:   &expiresAt,
	}

	if err := s.subscriptionRepo.Create(ctx, subscription); err != nil {
		return utils.WrapError(err, "ASSIGN_ERROR", "Failed to assign subscription", 500)
	}

	return nil
}

// GetActiveSubscription retrieves active subscription for a customer
func (s *SubscriptionService) GetActiveSubscription(ctx context.Context, customerID int64) (*domain.Subscription, error) {
	subscription, err := s.subscriptionRepo.GetActiveByCustomerID(ctx, customerID)
	if err != nil {
		return nil, utils.WrapError(err, "GET_ERROR", "Failed to retrieve subscription", 500)
	}

	return subscription, nil
}

// DeactivateSubscription deactivates a customer's active subscription
func (s *SubscriptionService) DeactivateSubscription(ctx context.Context, customerID int64) error {
	subscription, err := s.subscriptionRepo.GetActiveByCustomerID(ctx, customerID)
	if err != nil {
		return utils.WrapError(err, "DEACTIVATE_ERROR", "Failed to retrieve subscription", 500)
	}

	if subscription == nil {
		return utils.NewError("NO_ACTIVE_SUBSCRIPTION", "No active subscription found", 404)
	}

	if subscription.Status != domain.StatusActive {
		return utils.NewError("INVALID_STATUS", "Subscription is not active", 400)
	}

	now := time.Now()
	subscription.Status = domain.StatusInactive
	subscription.DeactivatedAt = &now

	if err := s.subscriptionRepo.Update(ctx, subscription); err != nil {
		return utils.WrapError(err, "DEACTIVATE_ERROR", "Failed to deactivate subscription", 500)
	}

	return nil
}

// UnassignSubscription removes a subscription assignment
func (s *SubscriptionService) UnassignSubscription(ctx context.Context, customerID, subscriptionID int64) error {
	subscription, err := s.subscriptionRepo.GetByID(ctx, subscriptionID)
	if err != nil {
		return utils.WrapError(err, "UNASSIGN_ERROR", "Failed to retrieve subscription", 500)
	}

	if subscription == nil {
		return utils.ErrNotFound
	}

	if subscription.CustomerID != customerID {
		return utils.NewError("UNAUTHORIZED", "Subscription does not belong to customer", 403)
	}

	now := time.Now()
	subscription.Status = domain.StatusInactive
	subscription.DeactivatedAt = &now

	if err := s.subscriptionRepo.Update(ctx, subscription); err != nil {
		return utils.WrapError(err, "UNASSIGN_ERROR", "Failed to unassign subscription", 500)
	}

	return nil
}

// GetSubscriptionHistory retrieves subscription history for a customer
func (s *SubscriptionService) GetSubscriptionHistory(ctx context.Context, customerID int64, page, limit int, sort string) ([]*domain.Subscription, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	if sort == "" {
		sort = "desc"
	}

	subscriptions, total, err := s.subscriptionRepo.ListByCustomerID(ctx, customerID, page, limit, sort)
	if err != nil {
		return nil, 0, utils.WrapError(err, "HISTORY_ERROR", "Failed to retrieve subscription history", 500)
	}

	return subscriptions, total, nil
}

// ListSubscriptions retrieves all subscriptions with optional status filter
func (s *SubscriptionService) ListSubscriptions(ctx context.Context, page, limit int, status *domain.SubscriptionStatus) ([]*domain.Subscription, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	subscriptions, total, err := s.subscriptionRepo.List(ctx, page, limit, status)
	if err != nil {
		return nil, 0, utils.WrapError(err, "LIST_ERROR", "Failed to list subscriptions", 500)
	}

	return subscriptions, total, nil
}

// GetDashboardData retrieves dashboard statistics
func (s *SubscriptionService) GetDashboardData(ctx context.Context) (*dto.DashboardData, error) {
	// This is a simplified version - in production, use optimized queries
	allCustomers, _, _ := s.customerRepo.List(ctx, 1, 1000, "")
	
	activeStatus := domain.StatusActive
	activeSubs, _, _ := s.subscriptionRepo.List(ctx, 1, 1000, &activeStatus)
	
	requestedStatus := domain.StatusRequested
	requestedSubs, _, _ := s.subscriptionRepo.List(ctx, 1, 1000, &requestedStatus)

	totalRevenue := 0.0
	for _, sub := range activeSubs {
		totalRevenue += sub.Price
	}

	// Get recent activities (simplified)
	recentSubs, _, _ := s.subscriptionRepo.List(ctx, 1, 10, nil)
	activities := make([]dto.RecentActivity, 0)
	for _, sub := range recentSubs {
		if sub.AssignedAt != nil {
			customer, _ := s.customerRepo.GetByID(ctx, sub.CustomerID)
			customerName := "Unknown"
			if customer != nil {
				customerName = customer.Name
			}
			activities = append(activities, dto.RecentActivity{
				Type:      "subscription_" + string(sub.Status),
				Customer:  customerName,
				Pack:      sub.PackName,
				Timestamp: sub.AssignedAt.Format(time.RFC3339),
			})
		}
	}

	return &dto.DashboardData{
		TotalCustomers:      len(allCustomers),
		ActiveSubscriptions: len(activeSubs),
		PendingRequests:    len(requestedSubs),
		TotalRevenue:        totalRevenue,
		RecentActivities:    activities,
	}, nil
}
