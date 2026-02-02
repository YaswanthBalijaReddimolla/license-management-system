package handler

import (
	"license-management-system/internal/dto"
	"license-management-system/internal/middleware"
	"license-management-system/internal/service"
	"license-management-system/internal/utils"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type SDKHandler struct {
	authService        *service.AuthService
	subscriptionService *service.SubscriptionService
}

func NewSDKHandler(
	authService *service.AuthService,
	subscriptionService *service.SubscriptionService,
) *SDKHandler {
	return &SDKHandler{
		authService:        authService,
		subscriptionService: subscriptionService,
	}
}

// SDKLogin handles SDK authentication
func (h *SDKHandler) SDKLogin(c *gin.Context) {
	var req dto.SDKAuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, utils.NewError("VALIDATION_ERROR", err.Error(), http.StatusBadRequest))
		return
	}

	response, err := h.authService.SDKAuth(c.Request.Context(), &req)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			utils.ErrorResponse(c, appErr)
		} else {
			utils.ErrorResponse(c, utils.ErrInternal)
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, response, "")
}

// GetSubscription handles getting current subscription (SDK)
func (h *SDKHandler) GetSubscription(c *gin.Context) {
	customerID, exists := c.Get(middleware.CustomerIDKey)
	if !exists {
		utils.ErrorResponse(c, utils.ErrUnauthorized)
		return
	}

	subscription, err := h.subscriptionService.GetActiveSubscription(c.Request.Context(), customerID.(int64))
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			utils.ErrorResponse(c, appErr)
		} else {
			utils.ErrorResponse(c, utils.ErrInternal)
		}
		return
	}

	if subscription == nil {
		utils.ErrorResponse(c, utils.NewError("NO_SUBSCRIPTION", "No active subscription found", http.StatusNotFound))
		return
	}

	response := &dto.CustomerSubscriptionResponse{
		Success: true,
		Subscription: &dto.SubscriptionDetail{
			ID: subscription.ID,
			Pack: dto.PackInfo{
				Name:          subscription.PackName,
				SKU:           subscription.PackSKU,
				Price:         subscription.Price,
				ValidityMonths: subscription.ValidityMonths,
			},
			Status:     string(subscription.Status),
			AssignedAt: utils.FormatTime(subscription.AssignedAt),
			ExpiresAt:  utils.FormatTime(subscription.ExpiresAt),
			IsValid:    subscription.IsValid(),
		},
	}

	utils.SuccessResponse(c, http.StatusOK, response, "")
}

// RequestSubscription handles subscription request (SDK)
func (h *SDKHandler) RequestSubscription(c *gin.Context) {
	customerID, exists := c.Get(middleware.CustomerIDKey)
	if !exists {
		utils.ErrorResponse(c, utils.ErrUnauthorized)
		return
	}

	var req dto.SubscriptionPackSKURequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, utils.NewError("VALIDATION_ERROR", err.Error(), http.StatusBadRequest))
		return
	}

	subscription, err := h.subscriptionService.RequestSubscription(c.Request.Context(), customerID.(int64), req.PackSKU)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			utils.ErrorResponse(c, appErr)
		} else {
			utils.ErrorResponse(c, utils.ErrInternal)
		}
		return
	}

	response := &dto.SubscriptionCreateResponse{
		Success: true,
		Message: "Subscription request submitted successfully",
		Subscription: &dto.SubscriptionResponse{
			ID:         subscription.ID,
			Status:     string(subscription.Status),
			RequestedAt: utils.FormatTime(subscription.RequestedAt),
		},
	}

	utils.SuccessResponse(c, http.StatusCreated, response, "")
}

// DeactivateSubscription handles subscription deactivation (SDK)
func (h *SDKHandler) DeactivateSubscription(c *gin.Context) {
	customerID, exists := c.Get(middleware.CustomerIDKey)
	if !exists {
		utils.ErrorResponse(c, utils.ErrUnauthorized)
		return
	}

	err := h.subscriptionService.DeactivateSubscription(c.Request.Context(), customerID.(int64))
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			utils.ErrorResponse(c, appErr)
		} else {
			utils.ErrorResponse(c, utils.ErrInternal)
		}
		return
	}

	response := &dto.DeactivateResponse{
		Success:      true,
		Message:      "Subscription deactivated successfully",
		DeactivatedAt: time.Now().Format(time.RFC3339),
	}

	utils.SuccessResponse(c, http.StatusOK, response, "")
}

// GetSubscriptionHistory handles getting subscription history (SDK)
func (h *SDKHandler) GetSubscriptionHistory(c *gin.Context) {
	customerID, exists := c.Get(middleware.CustomerIDKey)
	if !exists {
		utils.ErrorResponse(c, utils.ErrUnauthorized)
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	sort := c.DefaultQuery("sort", "desc")

	subscriptions, total, err := h.subscriptionService.GetSubscriptionHistory(
		c.Request.Context(), customerID.(int64), page, limit, sort)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			utils.ErrorResponse(c, appErr)
		} else {
			utils.ErrorResponse(c, utils.ErrInternal)
		}
		return
	}

	history := make([]dto.SubscriptionHistory, 0)
	for _, sub := range subscriptions {
		history = append(history, dto.SubscriptionHistory{
			ID:         sub.ID,
			PackName:   sub.PackName,
			Status:     string(sub.Status),
			AssignedAt: utils.FormatTime(sub.AssignedAt),
			ExpiresAt:  utils.FormatTime(sub.ExpiresAt),
		})
	}

	response := &dto.SubscriptionHistoryResponse{
		Success: true,
		History:  history,
		Pagination: dto.PaginationInfo{
			Page:  page,
			Limit: limit,
			Total: total,
		},
	}

	utils.SuccessResponse(c, http.StatusOK, response, "")
}
