package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"license-management-system/internal/domain"
	"license-management-system/internal/dto"
	"license-management-system/internal/repository"
	"license-management-system/internal/utils"
)

type AuthService struct {
	userRepo     repository.UserRepository
	customerRepo repository.CustomerRepository
	sdkKeyRepo   repository.SDKAPIKeyRepository
}

func NewAuthService(
	userRepo repository.UserRepository,
	customerRepo repository.CustomerRepository,
	sdkKeyRepo repository.SDKAPIKeyRepository,
) *AuthService {
	return &AuthService{
		userRepo:     userRepo,
		customerRepo: customerRepo,
		sdkKeyRepo:   sdkKeyRepo,
	}
}

// AdminLogin authenticates an admin user
func (s *AuthService) AdminLogin(ctx context.Context, req *dto.AdminLoginRequest) (*dto.LoginResponse, error) {
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, utils.WrapError(err, "LOGIN_ERROR", "Failed to authenticate", 500)
	}

	if user == nil {
		return nil, utils.NewError("INVALID_CREDENTIALS", "Invalid email or password", 401)
	}

	if !user.IsAdmin() {
		return nil, utils.NewError("UNAUTHORIZED", "Admin access required", 403)
	}

	if !utils.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, utils.NewError("INVALID_CREDENTIALS", "Invalid email or password", 401)
	}

	token, err := utils.GenerateToken(user)
	if err != nil {
		return nil, utils.WrapError(err, "TOKEN_ERROR", "Failed to generate token", 500)
	}

	return &dto.LoginResponse{
		Success:   true,
		Token:     token,
		Email:     user.Email,
		ExpiresIn: int(utils.GetExpirySeconds()),
	}, nil
}

// CustomerLogin authenticates a customer user
func (s *AuthService) CustomerLogin(ctx context.Context, req *dto.CustomerLoginRequest) (*dto.LoginResponse, error) {
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, utils.WrapError(err, "LOGIN_ERROR", "Failed to authenticate", 500)
	}

	if user == nil {
		return nil, utils.NewError("INVALID_CREDENTIALS", "Invalid email or password", 401)
	}

	if !user.IsCustomer() {
		return nil, utils.NewError("UNAUTHORIZED", "Customer access required", 403)
	}

	if !utils.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, utils.NewError("INVALID_CREDENTIALS", "Invalid email or password", 401)
	}

	customer, err := s.customerRepo.GetByUserID(ctx, user.ID)
	if err != nil {
		return nil, utils.WrapError(err, "CUSTOMER_ERROR", "Failed to retrieve customer", 500)
	}

	if customer == nil {
		return nil, utils.NewError("CUSTOMER_NOT_FOUND", "Customer profile not found", 404)
	}

	token, err := utils.GenerateToken(user)
	if err != nil {
		return nil, utils.WrapError(err, "TOKEN_ERROR", "Failed to generate token", 500)
	}

	return &dto.LoginResponse{
		Success:   true,
		Token:     token,
		Name:      customer.Name,
		Phone:     customer.Phone,
		ExpiresIn: int(utils.GetExpirySeconds()),
	}, nil
}

// CustomerSignup creates a new customer account
func (s *AuthService) CustomerSignup(ctx context.Context, req *dto.CustomerSignupRequest) (*dto.LoginResponse, error) {
	// Check if user already exists
	existingUser, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, utils.WrapError(err, "SIGNUP_ERROR", "Failed to check existing user", 500)
	}

	if existingUser != nil {
		return nil, utils.NewError("EMAIL_EXISTS", "Email already registered", 409)
	}

	// Hash password
	passwordHash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, utils.WrapError(err, "PASSWORD_ERROR", "Failed to hash password", 500)
	}

	// Create user
	user := &domain.User{
		Email:        req.Email,
		PasswordHash: passwordHash,
		Role:         domain.RoleCustomer,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, utils.WrapError(err, "SIGNUP_ERROR", "Failed to create user", 500)
	}

	// Create customer profile
	customer := &domain.Customer{
		UserID: user.ID,
		Name:   req.Name,
		Phone:  req.Phone,
	}

	if err := s.customerRepo.Create(ctx, customer); err != nil {
		return nil, utils.WrapError(err, "SIGNUP_ERROR", "Failed to create customer profile", 500)
	}

	// Generate token
	token, err := utils.GenerateToken(user)
	if err != nil {
		return nil, utils.WrapError(err, "TOKEN_ERROR", "Failed to generate token", 500)
	}

	return &dto.LoginResponse{
		Success:   true,
		Token:     token,
		Name:      customer.Name,
		Phone:     customer.Phone,
		ExpiresIn: int(utils.GetExpirySeconds()),
	}, nil
}

// SDKAuth authenticates a customer for SDK usage and generates API key
func (s *AuthService) SDKAuth(ctx context.Context, req *dto.SDKAuthRequest) (*dto.SDKAuthResponse, error) {
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, utils.WrapError(err, "AUTH_ERROR", "Failed to authenticate", 500)
	}

	if user == nil {
		return nil, utils.NewError("INVALID_CREDENTIALS", "Invalid email or password", 401)
	}

	if !user.IsCustomer() {
		return nil, utils.NewError("UNAUTHORIZED", "Customer access required", 403)
	}

	if !utils.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, utils.NewError("INVALID_CREDENTIALS", "Invalid email or password", 401)
	}

	customer, err := s.customerRepo.GetByUserID(ctx, user.ID)
	if err != nil {
		return nil, utils.WrapError(err, "CUSTOMER_ERROR", "Failed to retrieve customer", 500)
	}

	if customer == nil {
		return nil, utils.NewError("CUSTOMER_NOT_FOUND", "Customer profile not found", 404)
	}

	// Delete existing API key for user
	_ = s.sdkKeyRepo.DeleteByUserID(ctx, user.ID)

	// Generate new API key
	apiKey, err := generateAPIKey()
	if err != nil {
		return nil, utils.WrapError(err, "API_KEY_ERROR", "Failed to generate API key", 500)
	}

	// Create API key record (no expiry for now)
	sdkKey := &domain.SDKAPIKey{
		UserID: user.ID,
		APIKey: apiKey,
	}

	if err := s.sdkKeyRepo.Create(ctx, sdkKey); err != nil {
		return nil, utils.WrapError(err, "API_KEY_ERROR", "Failed to save API key", 500)
	}

	// Optionally generate JWT token as well
	token, _ := utils.GenerateToken(user)

	return &dto.SDKAuthResponse{
		Success:   true,
		APIKey:    apiKey,
		Token:     token,
		Name:      customer.Name,
		Phone:     customer.Phone,
		ExpiresIn: int(utils.GetExpirySeconds()),
	}, nil
}

// generateAPIKey generates a cryptographically secure API key
func generateAPIKey() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "sk-sdk-" + hex.EncodeToString(bytes), nil
}
