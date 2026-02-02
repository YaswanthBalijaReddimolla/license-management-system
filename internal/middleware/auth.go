package middleware

import (
	"license-management-system/internal/repository"
	"license-management-system/internal/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	UserIDKey   = "user_id"
	UserEmailKey = "email"
	UserRoleKey  = "role"
	CustomerIDKey = "customer_id"
)

// JWTAuthMiddleware validates JWT token
func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.ErrorResponse(c, utils.ErrUnauthorized)
			c.Abort()
			return
		}

		// Extract token from "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			utils.ErrorResponse(c, utils.ErrUnauthorized)
			c.Abort()
			return
		}

		token := parts[1]
		claims, err := utils.ValidateToken(token)
		if err != nil {
			utils.ErrorResponse(c, utils.ErrUnauthorized)
			c.Abort()
			return
		}

		// Store user info in context
		c.Set(UserIDKey, claims.UserID)
		c.Set(UserEmailKey, claims.Email)
		c.Set(UserRoleKey, claims.Role)

		// Get customer ID if customer
		if claims.Role == "customer" {
			customerRepo := repository.NewCustomerRepository()
			customer, _ := customerRepo.GetByUserID(c.Request.Context(), claims.UserID)
			if customer != nil {
				c.Set(CustomerIDKey, customer.ID)
			}
		}

		c.Next()
	}
}

// AdminOnlyMiddleware ensures only admin users can access
func AdminOnlyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get(UserRoleKey)
		if !exists {
			utils.ErrorResponse(c, utils.ErrUnauthorized)
			c.Abort()
			return
		}

		if role != "admin" {
			utils.ErrorResponse(c, utils.ErrForbidden)
			c.Abort()
			return
		}

		c.Next()
	}
}

// CustomerOnlyMiddleware ensures only customer users can access
func CustomerOnlyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get(UserRoleKey)
		if !exists {
			utils.ErrorResponse(c, utils.ErrUnauthorized)
			c.Abort()
			return
		}

		if role != "customer" {
			utils.ErrorResponse(c, utils.ErrForbidden)
			c.Abort()
			return
		}

		c.Next()
	}
}

// SDKAuthMiddleware validates SDK API key
func SDKAuthMiddleware(sdkKeyRepo repository.SDKAPIKeyRepository, userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			utils.ErrorResponse(c, utils.ErrUnauthorized)
			c.Abort()
			return
		}

		sdkKey, err := sdkKeyRepo.GetByAPIKey(c.Request.Context(), apiKey)
		if err != nil || sdkKey == nil {
			utils.ErrorResponse(c, utils.ErrUnauthorized)
			c.Abort()
			return
		}

		if sdkKey.IsExpired() {
			utils.ErrorResponse(c, utils.NewError("API_KEY_EXPIRED", "API key has expired", 401))
			c.Abort()
			return
		}

		// Get user
		user, err := userRepo.GetByID(c.Request.Context(), sdkKey.UserID)
		if err != nil || user == nil {
			utils.ErrorResponse(c, utils.ErrUnauthorized)
			c.Abort()
			return
		}

		// Store user info in context
		c.Set(UserIDKey, user.ID)
		c.Set(UserEmailKey, user.Email)
		c.Set(UserRoleKey, user.Role)

		// Get customer ID if customer
		if user.IsCustomer() {
			customerRepo := repository.NewCustomerRepository()
			customer, _ := customerRepo.GetByUserID(c.Request.Context(), user.ID)
			if customer != nil {
				c.Set(CustomerIDKey, customer.ID)
			}
		}

		c.Next()
	}
}
