package api

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Mnichus3142/Feidipides/database"
	"github.com/Mnichus3142/Feidipides/levelParser"
	"github.com/Mnichus3142/Feidipides/notify"
	"github.com/Mnichus3142/Feidipides/stream"
	"github.com/gin-gonic/gin"
)

type AlertRequest struct {
	Service   string `json:"service" example:"billing-api"`
	Level     string `json:"level" example:"error"`
	Message   string `json:"message" example:"payment failed"`
	Timestamp string `json:"timestamp" example:"2026-11-30T21:00:00Z"`
}

type StatusResponse struct {
	Status string `json:"status" example:"Alert saved"`
}

type ErrorResponse struct {
	Error string `json:"error" example:"message is required"`
}

// PostAlerts godoc
// @Summary      Create external alert
// @Description  Stores an alert for a service. Level is optional and can be inferred from message.
// @Tags         alerts
// @Accept       json
// @Produce      json
// @Param        body  body      AlertRequest  true  "Alert payload"
// @Success      200   {object}  StatusResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /api/alerts [post]
func PostAlerts(db *sql.DB, hostname string, notifier *notify.Notifier, hub *stream.Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req AlertRequest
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

		if hub != nil {
			hub.Publish(stream.Event{
				Kind:     stream.KindService,
				Hostname: hostname,
				Service:  service,
				Row: database.LogRow{
					Timestamp: ts.UTC().Format(time.RFC3339Nano),
					Service:   service,
					Level:     level,
					Message:   message,
				},
			})
		}

		if notifier != nil {
			notifier.NotifyAsync(context.WithoutCancel(c.Request.Context()), notify.Event{
				Source:  service,
				Kind:    "service",
				Level:   level,
				Message: message,
				Host:    hostname,
				Time:    ts,
			})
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
