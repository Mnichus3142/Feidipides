package api

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Mnichus3142/Feidipides/database"
	"github.com/Mnichus3142/Feidipides/levelParser"
	"github.com/gin-gonic/gin"
)

type alertRequest struct {
	Service   string `json:"service"`
	Level     string `json:"level"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
}

// PostAlerts stores an external service alert. No container linking here.
func PostAlerts(db *sql.DB, hostname string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req alertRequest
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid alert data"})
			return
		}

		service := strings.TrimSpace(req.Service)
		if service == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "service is required"})
			return
		}

		message := strings.TrimSpace(req.Message)
		if message == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "message is required"})
			return
		}

		level := strings.TrimSpace(req.Level)
		if level == "" {
			level = levelParser.LevelParser(message)
		} else {
			level = levelParser.LevelParser(level)
		}

		ts, err := parseAlertTimestamp(req.Timestamp)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid timestamp"})
			return
		}

		event := database.AlertEvent{
			Time:    ts,
			Service: service,
			Level:   level,
			Message: message,
		}

		if err := database.InsertAlert(c.Request.Context(), db, hostname, event); err != nil {
			slog.Error("failed to save alert", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save alert"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "Alert saved"})
	}
}

func parseAlertTimestamp(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Now().UTC(), nil
	}

	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
	}
	for _, layout := range layouts {
		if ts, err := time.Parse(layout, raw); err == nil {
			return ts.UTC(), nil
		}
	}
	return time.Time{}, errors.New("invalid timestamp")
}
