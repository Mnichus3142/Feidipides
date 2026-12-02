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

func RequireTokenWS() gin.HandlerFunc {
	token := config.APIToken()
	if token == "" {
		if config.Production() {
			slog.Error("API_TOKEN is empty; refusing /api websocket")
			return func(c *gin.Context) {
				c.AbortWithStatus(http.StatusUnauthorized)
			}
		}
		return func(c *gin.Context) {
			c.Next()
		}
	}

	expected := sha256.Sum256([]byte(token))
	return func(c *gin.Context) {
		got := requestToken(c)
		sum := sha256.Sum256([]byte(got))
		if subtle.ConstantTimeCompare(expected[:], sum[:]) != 1 {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Next()
	}
}

func requestToken(c *gin.Context) string {
	if t := bearerToken(c.GetHeader("Authorization")); t != "" {
		return t
	}
	return strings.TrimSpace(c.Query("token"))
}
