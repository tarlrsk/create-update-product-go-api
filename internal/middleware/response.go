package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	responseKey = "_response"
	statusKey   = "_status"
)

// APIResponse represents the standard API response envelope.
type APIResponse struct {
	Successful bool        `json:"successful"`
	ErrorCode  string      `json:"error_code"`
	Data       interface{} `json:"data"`
}

// SetSuccess stores a success response in the gin context for the middleware to write.
func SetSuccess(c *gin.Context, status int, data interface{}) {
	c.Set(statusKey, status)
	c.Set(responseKey, APIResponse{
		Successful: true,
		Data:       data,
	})
}

// ResponseMiddleware writes the JSON response envelope automatically.
//   - On success: reads the response stored via SetSuccess.
//   - On error: inspects c.Errors for an *AppError and maps it to the proper status/code.
func ResponseMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if c.Writer.Written() {
			return
		}

		// Check for errors added via c.Error()
		if len(c.Errors) > 0 {
			lastErr := c.Errors.Last().Err
			var appErr *AppError
			if errors.As(lastErr, &appErr) {
				c.JSON(appErr.Status, APIResponse{
					Successful: false,
					ErrorCode:  appErr.ErrorCode,
				})
			} else {
				c.JSON(http.StatusInternalServerError, APIResponse{
					Successful: false,
					ErrorCode:  "INTERNAL_ERROR",
				})
			}
			return
		}

		// Success path
		val, exists := c.Get(responseKey)
		if !exists {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Successful: false,
				ErrorCode:  "INTERNAL_ERROR",
			})
			return
		}

		status := c.GetInt(statusKey)
		c.JSON(status, val)
	}
}
