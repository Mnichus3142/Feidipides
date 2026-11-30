package api

import (
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/Mnichus3142/Feidipides/database"
	"github.com/gin-gonic/gin"
)

// GetLogs godoc
// @Summary      List logs or service alerts
// @Description  Pass hostname for container logs, or service for alerts from that service.
// @Tags         logs
// @Produce      json
// @Param        hostname  query     string  false  "Host name (container logs)"
// @Param        service   query     string  false  "Service name (alerts)"
// @Param        level     query     string  false  "Filter by level"
// @Param        limit     query     int     false  "Max rows (1-200)"  default(50)
// @Param        since     query     string  false  "RFC3339 lower bound"
// @Param        until     query     string  false  "RFC3339 upper bound"
// @Success      200       {array}   database.LogRow
// @Failure      400       {object}  ErrorResponse
// @Failure      500       {object}  ErrorResponse
// @Router       /api/logs [get]
func GetLogs(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var query struct {
			Hostname string `form:"hostname"`
			Service  string `form:"service"`
			Level    string `form:"level"`
			Limit    int    `form:"limit"`
			Since    string `form:"since"`
			Until    string `form:"until"`
		}
		query.Limit = 50

		if err := c.ShouldBindQuery(&query); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
			return
		}

		query.Hostname = strings.TrimSpace(query.Hostname)
		query.Service = strings.TrimSpace(query.Service)
		if query.Hostname == "" && query.Service == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "hostname or service is required"})
			return
		}

		if query.Limit <= 0 || query.Limit > database.MaxLogLimit {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("limit must be between 1 and %d", database.MaxLogLimit)})
			return
		}

		rows, err := database.GetLogs(c.Request.Context(), db, database.ListLogsFilter{
			Hostname: query.Hostname,
			Service:  query.Service,
			Level:    query.Level,
			Limit:    query.Limit,
			Since:    query.Since,
			Until:    query.Until,
		})
		if err != nil {
			slog.Error("failed to fetch logs", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch logs"})
			return
		}

		c.JSON(http.StatusOK, rows)
	}
}
