package repository

import (
	"context"
	"license-management-system/internal/domain"
)

// UserRepository defines user data access operations
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id int64) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
}

// CustomerRepository defines customer data access operations
type CustomerRepository interface {
	Create(ctx context.Context, customer *domain.Customer) error
	GetByID(ctx context.Context, id int64) (*domain.Customer, error)
	GetByUserID(ctx context.Context, userID int64) (*domain.Customer, error)
	Update(ctx context.Context, customer *domain.Customer) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, page, limit int, search string) ([]*domain.Customer, int, error)
}

// SubscriptionPackRepository defines subscription pack data access operations
type SubscriptionPackRepository interface {
	Create(ctx context.Context, pack *domain.SubscriptionPack) error
	GetByID(ctx context.Context, id int64) (*domain.SubscriptionPack, error)
	GetBySKU(ctx context.Context, sku string) (*domain.SubscriptionPack, error)
	Update(ctx context.Context, pack *domain.SubscriptionPack) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, page, limit int) ([]*domain.SubscriptionPack, int, error)
}

// SubscriptionRepository defines subscription data access operations
type SubscriptionRepository interface {
	Create(ctx context.Context, subscription *domain.Subscription) error
	GetByID(ctx context.Context, id int64) (*domain.Subscription, error)
	GetActiveByCustomerID(ctx context.Context, customerID int64) (*domain.Subscription, error)
	Update(ctx context.Context, subscription *domain.Subscription) error
	ListByCustomerID(ctx context.Context, customerID int64, page, limit int, sort string) ([]*domain.Subscription, int, error)
	List(ctx context.Context, page, limit int, status *domain.SubscriptionStatus) ([]*domain.Subscription, int, error)
	GetByCustomerAndStatus(ctx context.Context, customerID int64, status domain.SubscriptionStatus) (*domain.Subscription, error)
}

// SDKAPIKeyRepository defines SDK API key data access operations
type SDKAPIKeyRepository interface {
	Create(ctx context.Context, key *domain.SDKAPIKey) error
	GetByAPIKey(ctx context.Context, apiKey string) (*domain.SDKAPIKey, error)
	GetByUserID(ctx context.Context, userID int64) (*domain.SDKAPIKey, error)
	Delete(ctx context.Context, id int64) error
	DeleteByUserID(ctx context.Context, userID int64) error
}
