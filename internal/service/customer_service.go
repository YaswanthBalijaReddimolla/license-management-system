package service

import (
	"context"
	"license-management-system/internal/domain"
	"license-management-system/internal/dto"
	"license-management-system/internal/repository"
	"license-management-system/internal/utils"
)

type CustomerService struct {
	customerRepo repository.CustomerRepository
	userRepo     repository.UserRepository
}

func NewCustomerService(
	customerRepo repository.CustomerRepository,
	userRepo repository.UserRepository,
) *CustomerService {
	return &CustomerService{
		customerRepo: customerRepo,
		userRepo:     userRepo,
	}
}

// CreateCustomer creates a new customer
func (s *CustomerService) CreateCustomer(ctx context.Context, req *dto.CustomerCreateRequest) (*domain.Customer, error) {
	// Check if user with email exists
	existingUser, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, utils.WrapError(err, "CREATE_ERROR", "Failed to check existing user", 500)
	}

	if existingUser != nil {
		return nil, utils.NewError("EMAIL_EXISTS", "Email already registered", 409)
	}

	// Create user account (with default password - in production, send password reset email)
	passwordHash, err := utils.HashPassword("temp_password_change_me")
	if err != nil {
		return nil, utils.WrapError(err, "PASSWORD_ERROR", "Failed to hash password", 500)
	}

	user := &domain.User{
		Email:        req.Email,
		PasswordHash: passwordHash,
		Role:         domain.RoleCustomer,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, utils.WrapError(err, "CREATE_ERROR", "Failed to create user", 500)
	}

	// Create customer profile
	customer := &domain.Customer{
		UserID: user.ID,
		Name:   req.Name,
		Phone:  req.Phone,
	}

	if err := s.customerRepo.Create(ctx, customer); err != nil {
		return nil, utils.WrapError(err, "CREATE_ERROR", "Failed to create customer", 500)
	}

	return customer, nil
}

// GetCustomer retrieves a customer by ID
func (s *CustomerService) GetCustomer(ctx context.Context, id int64) (*domain.Customer, error) {
	customer, err := s.customerRepo.GetByID(ctx, id)
	if err != nil {
		return nil, utils.WrapError(err, "GET_ERROR", "Failed to retrieve customer", 500)
	}

	if customer == nil {
		return nil, utils.ErrNotFound
	}

	return customer, nil
}

// UpdateCustomer updates customer information
func (s *CustomerService) UpdateCustomer(ctx context.Context, id int64, req *dto.CustomerUpdateRequest) (*domain.Customer, error) {
	customer, err := s.customerRepo.GetByID(ctx, id)
	if err != nil {
		return nil, utils.WrapError(err, "UPDATE_ERROR", "Failed to retrieve customer", 500)
	}

	if customer == nil {
		return nil, utils.ErrNotFound
	}

	// Update fields
	if req.Name != "" {
		customer.Name = req.Name
	}
	if req.Phone != "" {
		customer.Phone = req.Phone
	}

	if err := s.customerRepo.Update(ctx, customer); err != nil {
		return nil, utils.WrapError(err, "UPDATE_ERROR", "Failed to update customer", 500)
	}

	return customer, nil
}

// DeleteCustomer soft deletes a customer
func (s *CustomerService) DeleteCustomer(ctx context.Context, id int64) error {
	customer, err := s.customerRepo.GetByID(ctx, id)
	if err != nil {
		return utils.WrapError(err, "DELETE_ERROR", "Failed to retrieve customer", 500)
	}

	if customer == nil {
		return utils.ErrNotFound
	}

	if err := s.customerRepo.Delete(ctx, id); err != nil {
		return utils.WrapError(err, "DELETE_ERROR", "Failed to delete customer", 500)
	}

	return nil
}

// ListCustomers retrieves a paginated list of customers
func (s *CustomerService) ListCustomers(ctx context.Context, page, limit int, search string) ([]*domain.Customer, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	customers, total, err := s.customerRepo.List(ctx, page, limit, search)
	if err != nil {
		return nil, 0, utils.WrapError(err, "LIST_ERROR", "Failed to list customers", 500)
	}

	return customers, total, nil
}
