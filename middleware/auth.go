package middleware

import (
	"crypto/sha256"
	"crypto/subtle"
	"log/slog"
	"net/http"
	"strings"

	"github.com/Mnichus3142/Feidipides/config"
	"github.com/gin-gonic/gin"
)

// RequireToken gates /api with a bearer token.
// An empty token is allowed only outside production, and that choice is logged once.
func RequireToken() gin.HandlerFunc {
	token := config.APIToken()
	if token == "" {
		if config.Production() {
			slog.Error("API_TOKEN is empty; refusing /api")
			return func(c *gin.Context) {
				c.AbortWithStatus(http.StatusUnauthorized)
			}
		}
		slog.Warn("API_TOKEN is empty; /api accepts requests without a token")
		return func(c *gin.Context) {
			c.Next()
		}
	}

	expected := sha256.Sum256([]byte(token))
	return func(c *gin.Context) {
		got := sha256.Sum256([]byte(bearerToken(c.GetHeader("Authorization"))))
		if subtle.ConstantTimeCompare(expected[:], got[:]) != 1 {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Next()
	}
}

func bearerToken(header string) string {
	const prefix = "Bearer "
	if len(header) < len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return ""
	}
	return strings.TrimSpace(header[len(prefix):])
}
