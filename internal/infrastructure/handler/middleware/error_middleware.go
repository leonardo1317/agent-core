package middleware

import (
	"github.com/leonardo1317/agent-core/internal/infrastructure/handler"

	"github.com/gin-gonic/gin"
)

func ErrorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 {
			return
		}
		
		status, body := handler.HandleError(c.Errors.Last().Err)
		c.JSON(status, body)
	}
}