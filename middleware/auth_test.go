package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestRequireToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("APP_ENV", "development")
	t.Setenv("API_TOKEN", "s3cret")

	router := gin.New()
	router.Use(RequireToken())
	router.GET("/api/logs", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	missing := httptest.NewRecorder()
	router.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/api/logs", nil))
	require.Equal(t, http.StatusUnauthorized, missing.Code)

	wrong := httptest.NewRecorder()
	wrongReq := httptest.NewRequest(http.MethodGet, "/api/logs", nil)
	wrongReq.Header.Set("Authorization", "Bearer nope")
	router.ServeHTTP(wrong, wrongReq)
	require.Equal(t, http.StatusUnauthorized, wrong.Code)

	ok := httptest.NewRecorder()
	okReq := httptest.NewRequest(http.MethodGet, "/api/logs", nil)
	okReq.Header.Set("Authorization", "Bearer s3cret")
	router.ServeHTTP(ok, okReq)
	require.Equal(t, http.StatusOK, ok.Code)
}

func TestRequireTokenDevelopmentWithoutToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("APP_ENV", "development")
	t.Setenv("API_TOKEN", "")

	router := gin.New()
	router.Use(RequireToken())
	router.GET("/api/logs", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/logs", nil))
	require.Equal(t, http.StatusOK, rec.Code)
}
