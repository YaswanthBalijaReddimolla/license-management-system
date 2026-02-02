package handler

import (
	"license-management-system/internal/domain"
	"license-management-system/internal/dto"
	"license-management-system/internal/service"
	"license-management-system/internal/utils"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	customerService     *service.CustomerService
	packService         *service.PackService
	subscriptionService *service.SubscriptionService
}

func NewAdminHandler(
	customerService *service.CustomerService,
	packService *service.PackService,
	subscriptionService *service.SubscriptionService,
) *AdminHandler {
	return &AdminHandler{
		customerService:     customerService,
		packService:         packService,
		subscriptionService: subscriptionService,
	}
}

// GetDashboard handles getting dashboard data
func (h *AdminHandler) GetDashboard(c *gin.Context) {
	data, err := h.subscriptionService.GetDashboardData(c.Request.Context())
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			utils.ErrorResponse(c, appErr)
		} else {
			utils.ErrorResponse(c, utils.ErrInternal)
		}
		return
	}

	response := &dto.DashboardResponse{
		Success: true,
		Data:    *data,
	}

	utils.SuccessResponse(c, http.StatusOK, response, "")
}

// ListCustomers handles listing customers
func (h *AdminHandler) ListCustomers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := c.Query("search")

	customers, total, err := h.customerService.ListCustomers(c.Request.Context(), page, limit, search)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			utils.ErrorResponse(c, appErr)
		} else {
			utils.ErrorResponse(c, utils.ErrInternal)
		}
		return
	}

	customerResponses := make([]dto.CustomerResponse, 0)
	for _, customer := range customers {
		customerResponses = append(customerResponses, dto.CustomerResponse{
			ID:        customer.ID,
			Name:      customer.Name,
			Phone:     customer.Phone,
			CreatedAt: customer.CreatedAt.Format(time.RFC3339),
			UpdatedAt: customer.UpdatedAt.Format(time.RFC3339),
		})
	}

	response := map[string]interface{}{
		"success": true,
		"customers": customerResponses,
		"pagination": map[string]interface{}{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	}
	c.JSON(http.StatusOK, response)
}

// CreateCustomer handles creating a customer
func (h *AdminHandler) CreateCustomer(c *gin.Context) {
	var req dto.CustomerCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, utils.NewError("VALIDATION_ERROR", err.Error(), http.StatusBadRequest))
		return
	}

	customer, err := h.customerService.CreateCustomer(c.Request.Context(), &req)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			utils.ErrorResponse(c, appErr)
		} else {
			utils.ErrorResponse(c, utils.ErrInternal)
		}
		return
	}

	response := dto.CustomerResponse{
		ID:        customer.ID,
		Name:      customer.Name,
		Phone:     customer.Phone,
		CreatedAt: customer.CreatedAt.Format(time.RFC3339),
		UpdatedAt: customer.UpdatedAt.Format(time.RFC3339),
	}

	utils.SuccessResponse(c, http.StatusCreated, map[string]interface{}{
		"success":  true,
		"customer": response,
	}, "")
}

// GetCustomer handles getting a customer
func (h *AdminHandler) GetCustomer(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("customer_id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, utils.NewError("INVALID_ID", "Invalid customer ID", http.StatusBadRequest))
		return
	}

	customer, err := h.customerService.GetCustomer(c.Request.Context(), id)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			utils.ErrorResponse(c, appErr)
		} else {
			utils.ErrorResponse(c, utils.ErrInternal)
		}
		return
	}

	response := dto.CustomerResponse{
		ID:        customer.ID,
		Name:      customer.Name,
		Phone:     customer.Phone,
		CreatedAt: customer.CreatedAt.Format(time.RFC3339),
		UpdatedAt: customer.UpdatedAt.Format(time.RFC3339),
	}

	utils.SuccessResponse(c, http.StatusOK, map[string]interface{}{
		"success":  true,
		"customer": response,
	}, "")
}

// UpdateCustomer handles updating a customer
func (h *AdminHandler) UpdateCustomer(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("customer_id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, utils.NewError("INVALID_ID", "Invalid customer ID", http.StatusBadRequest))
		return
	}

	var req dto.CustomerUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, utils.NewError("VALIDATION_ERROR", err.Error(), http.StatusBadRequest))
		return
	}

	customer, err := h.customerService.UpdateCustomer(c.Request.Context(), id, &req)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			utils.ErrorResponse(c, appErr)
		} else {
			utils.ErrorResponse(c, utils.ErrInternal)
		}
		return
	}

	response := dto.CustomerResponse{
		ID:        customer.ID,
		Name:      customer.Name,
		Phone:     customer.Phone,
		CreatedAt: customer.CreatedAt.Format(time.RFC3339),
		UpdatedAt: customer.UpdatedAt.Format(time.RFC3339),
	}

	utils.SuccessResponse(c, http.StatusOK, map[string]interface{}{
		"success":  true,
		"customer": response,
	}, "")
}

// DeleteCustomer handles deleting a customer
func (h *AdminHandler) DeleteCustomer(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("customer_id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, utils.NewError("INVALID_ID", "Invalid customer ID", http.StatusBadRequest))
		return
	}

	if err := h.customerService.DeleteCustomer(c.Request.Context(), id); err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			utils.ErrorResponse(c, appErr)
		} else {
			utils.ErrorResponse(c, utils.ErrInternal)
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, nil, "Customer deleted successfully")
}

// ListPacks handles listing subscription packs
func (h *AdminHandler) ListPacks(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	packs, total, err := h.packService.ListPacks(c.Request.Context(), page, limit)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			utils.ErrorResponse(c, appErr)
		} else {
			utils.ErrorResponse(c, utils.ErrInternal)
		}
		return
	}

	packResponses := make([]dto.SubscriptionPackResponse, 0)
	for _, pack := range packs {
		packResponses = append(packResponses, dto.SubscriptionPackResponse{
			ID:            pack.ID,
			Name:          pack.Name,
			Description:   pack.Description,
			SKU:           pack.SKU,
			Price:         pack.Price,
			ValidityMonths: pack.ValidityMonths,
			CreatedAt:     pack.CreatedAt.Format(time.RFC3339),
			UpdatedAt:     pack.UpdatedAt.Format(time.RFC3339),
		})
	}

	response := map[string]interface{}{
		"success": true,
		"packs": packResponses,
		"pagination": map[string]interface{}{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	}
	c.JSON(http.StatusOK, response)
}

// CreatePack handles creating a subscription pack
func (h *AdminHandler) CreatePack(c *gin.Context) {
	var req dto.SubscriptionPackCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, utils.NewError("VALIDATION_ERROR", err.Error(), http.StatusBadRequest))
		return
	}

	pack, err := h.packService.CreatePack(c.Request.Context(), &req)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			utils.ErrorResponse(c, appErr)
		} else {
			utils.ErrorResponse(c, utils.ErrInternal)
		}
		return
	}

	response := dto.SubscriptionPackResponse{
		ID:            pack.ID,
		Name:          pack.Name,
		Description:   pack.Description,
		SKU:           pack.SKU,
		Price:         pack.Price,
		ValidityMonths: pack.ValidityMonths,
		CreatedAt:     pack.CreatedAt.Format(time.RFC3339),
		UpdatedAt:     pack.UpdatedAt.Format(time.RFC3339),
	}

	utils.SuccessResponse(c, http.StatusCreated, map[string]interface{}{
		"success": true,
		"pack":    response,
	}, "")
}

// UpdatePack handles updating a subscription pack
func (h *AdminHandler) UpdatePack(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("pack_id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, utils.NewError("INVALID_ID", "Invalid pack ID", http.StatusBadRequest))
		return
	}

	var req dto.SubscriptionPackUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, utils.NewError("VALIDATION_ERROR", err.Error(), http.StatusBadRequest))
		return
	}

	pack, err := h.packService.UpdatePack(c.Request.Context(), id, &req)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			utils.ErrorResponse(c, appErr)
		} else {
			utils.ErrorResponse(c, utils.ErrInternal)
		}
		return
	}

	response := dto.SubscriptionPackResponse{
		ID:            pack.ID,
		Name:          pack.Name,
		Description:   pack.Description,
		SKU:           pack.SKU,
		Price:         pack.Price,
		ValidityMonths: pack.ValidityMonths,
		CreatedAt:     pack.CreatedAt.Format(time.RFC3339),
		UpdatedAt:     pack.UpdatedAt.Format(time.RFC3339),
	}

	utils.SuccessResponse(c, http.StatusOK, map[string]interface{}{
		"success": true,
		"pack":    response,
	}, "")
}

// DeletePack handles deleting a subscription pack
func (h *AdminHandler) DeletePack(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("pack_id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, utils.NewError("INVALID_ID", "Invalid pack ID", http.StatusBadRequest))
		return
	}

	if err := h.packService.DeletePack(c.Request.Context(), id); err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			utils.ErrorResponse(c, appErr)
		} else {
			utils.ErrorResponse(c, utils.ErrInternal)
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, nil, "Subscription pack deleted successfully")
}

// ListSubscriptions handles listing all subscriptions
func (h *AdminHandler) ListSubscriptions(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	statusStr := c.Query("status")

	var status *domain.SubscriptionStatus
	if statusStr != "" {
		s := domain.SubscriptionStatus(statusStr)
		status = &s
	}

	subscriptions, total, err := h.subscriptionService.ListSubscriptions(c.Request.Context(), page, limit, status)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			utils.ErrorResponse(c, appErr)
		} else {
			utils.ErrorResponse(c, utils.ErrInternal)
		}
		return
	}

	subResponses := make([]dto.SubscriptionResponse, 0)
	for _, sub := range subscriptions {
		subResponses = append(subResponses, dto.SubscriptionResponse{
			ID:            sub.ID,
			CustomerID:    sub.CustomerID,
			PackID:        sub.PackID,
			Status:        string(sub.Status),
			PackName:      sub.PackName,
			PackSKU:       sub.PackSKU,
			Price:         sub.Price,
			ValidityMonths: sub.ValidityMonths,
			RequestedAt:   utils.FormatTime(sub.RequestedAt),
			ApprovedAt:    utils.FormatTime(sub.ApprovedAt),
			AssignedAt:    utils.FormatTime(sub.AssignedAt),
			ExpiresAt:     utils.FormatTime(sub.ExpiresAt),
			DeactivatedAt: utils.FormatTime(sub.DeactivatedAt),
			CreatedAt:     sub.CreatedAt.Format(time.RFC3339),
			UpdatedAt:     sub.UpdatedAt.Format(time.RFC3339),
		})
	}

	response := map[string]interface{}{
		"success": true,
		"subscriptions": subResponses,
		"pagination": map[string]interface{}{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	}
	c.JSON(http.StatusOK, response)
}

// ApproveSubscription handles approving a subscription request
func (h *AdminHandler) ApproveSubscription(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("subscription_id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, utils.NewError("INVALID_ID", "Invalid subscription ID", http.StatusBadRequest))
		return
	}

	if err := h.subscriptionService.ApproveSubscription(c.Request.Context(), id); err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			utils.ErrorResponse(c, appErr)
		} else {
			utils.ErrorResponse(c, utils.ErrInternal)
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, nil, "Subscription approved successfully")
}

// AssignSubscription handles assigning a subscription to a customer
func (h *AdminHandler) AssignSubscription(c *gin.Context) {
	customerID, err := strconv.ParseInt(c.Param("customer_id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, utils.NewError("INVALID_ID", "Invalid customer ID", http.StatusBadRequest))
		return
	}

	var req dto.AssignSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, utils.NewError("VALIDATION_ERROR", err.Error(), http.StatusBadRequest))
		return
	}

	if err := h.subscriptionService.AssignSubscription(c.Request.Context(), customerID, req.PackID); err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			utils.ErrorResponse(c, appErr)
		} else {
			utils.ErrorResponse(c, utils.ErrInternal)
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, nil, "Subscription assigned successfully")
}

// UnassignSubscription handles unassigning a subscription
func (h *AdminHandler) UnassignSubscription(c *gin.Context) {
	customerID, err := strconv.ParseInt(c.Param("customer_id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, utils.NewError("INVALID_ID", "Invalid customer ID", http.StatusBadRequest))
		return
	}

	subscriptionID, err := strconv.ParseInt(c.Param("subscription_id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, utils.NewError("INVALID_ID", "Invalid subscription ID", http.StatusBadRequest))
		return
	}

	if err := h.subscriptionService.UnassignSubscription(c.Request.Context(), customerID, subscriptionID); err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			utils.ErrorResponse(c, appErr)
		} else {
			utils.ErrorResponse(c, utils.ErrInternal)
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, nil, "Subscription unassigned successfully")
}
