package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestRequireTokenWS_QueryAndHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("APP_ENV", "development")
	t.Setenv("API_TOKEN", "s3cret")

	router := gin.New()
	router.Use(RequireTokenWS())
	router.GET("/api/ws/logs", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	missing := httptest.NewRecorder()
	router.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/api/ws/logs", nil))
	require.Equal(t, http.StatusUnauthorized, missing.Code)

	wrongQuery := httptest.NewRecorder()
	router.ServeHTTP(wrongQuery, httptest.NewRequest(http.MethodGet, "/api/ws/logs?token=nope", nil))
	require.Equal(t, http.StatusUnauthorized, wrongQuery.Code)

	okQuery := httptest.NewRecorder()
	router.ServeHTTP(okQuery, httptest.NewRequest(http.MethodGet, "/api/ws/logs?token=s3cret", nil))
	require.Equal(t, http.StatusOK, okQuery.Code)

	okHeader := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/ws/logs", nil)
	req.Header.Set("Authorization", "Bearer s3cret")
	router.ServeHTTP(okHeader, req)
	require.Equal(t, http.StatusOK, okHeader.Code)
}
