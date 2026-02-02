package handler

import (
	"license-management-system/internal/dto"
	"license-management-system/internal/service"
	"license-management-system/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// AdminLogin handles admin login
func (h *AuthHandler) AdminLogin(c *gin.Context) {
	var req dto.AdminLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, utils.NewError("VALIDATION_ERROR", err.Error(), http.StatusBadRequest))
		return
	}

	response, err := h.authService.AdminLogin(c.Request.Context(), &req)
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

// CustomerLogin handles customer login
func (h *AuthHandler) CustomerLogin(c *gin.Context) {
	var req dto.CustomerLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, utils.NewError("VALIDATION_ERROR", err.Error(), http.StatusBadRequest))
		return
	}

	response, err := h.authService.CustomerLogin(c.Request.Context(), &req)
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

// CustomerSignup handles customer signup
func (h *AuthHandler) CustomerSignup(c *gin.Context) {
	var req dto.CustomerSignupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, utils.NewError("VALIDATION_ERROR", err.Error(), http.StatusBadRequest))
		return
	}

	response, err := h.authService.CustomerSignup(c.Request.Context(), &req)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			utils.ErrorResponse(c, appErr)
		} else {
			utils.ErrorResponse(c, utils.ErrInternal)
		}
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, response, "Account created successfully")
}
