package middleware

import (
	"license-management-system/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorHandlerMiddleware handles panics and errors
func ErrorHandlerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				utils.ErrorResponse(c, utils.NewError("INTERNAL_ERROR", "Internal server error", http.StatusInternalServerError))
				c.Abort()
			}
		}()

		c.Next()
	}
}
