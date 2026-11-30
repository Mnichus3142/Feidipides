package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGetLogsRejectsLimitAboveMax(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/logs", GetLogs(nil))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/logs?hostname=testhost&limit=10000", nil)
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
}
