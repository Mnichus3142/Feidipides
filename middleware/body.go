package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const MaxBodyBytes int64 = 256 << 10

// LimitBody caps request bodies on /api.
func LimitBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > MaxBodyBytes {
			c.AbortWithStatus(http.StatusRequestEntityTooLarge)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxBodyBytes)
		c.Next()
	}
}
