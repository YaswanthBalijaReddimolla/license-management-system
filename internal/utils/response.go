package utils

import (
	"time"

	"github.com/gin-gonic/gin"
)

// Response represents a standard API response
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
	Error   interface{} `json:"error,omitempty"`
}

// PaginationResponse represents a paginated response
type PaginationResponse struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// SuccessResponse sends a success response
func SuccessResponse(c *gin.Context, status int, data interface{}, message string) {
	response := Response{
		Success: true,
		Data:    data,
		Message: message,
	}
	c.JSON(status, response)
}

// ErrorResponse sends an error response
func ErrorResponse(c *gin.Context, err *AppError) {
	response := Response{
		Success: false,
		Message: err.Message,
		Error:   err.Code,
	}
	c.JSON(err.Status, response)
}

// PaginatedResponse sends a paginated success response
func PaginatedResponse(c *gin.Context, status int, data interface{}, pagination PaginationResponse) {
	response := Response{
		Success: true,
		Data: map[string]interface{}{
			"items":      data,
			"pagination": pagination,
		},
	}
	c.JSON(status, response)
}

// CalculateTotalPages calculates total pages for pagination
func CalculateTotalPages(total, limit int) int {
	if limit <= 0 {
		return 0
	}
	pages := total / limit
	if total%limit > 0 {
		pages++
	}
	return pages
}

// FormatTime formats a time pointer to RFC3339 string
func FormatTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(time.RFC3339)
}
