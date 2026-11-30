package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/Mnichus3142/Feidipides/collector"
	"github.com/Mnichus3142/Feidipides/logs"
	"github.com/Mnichus3142/Feidipides/middleware"
	"github.com/gin-gonic/gin"
)

func main() {
	// ======================================================
	// Logs preparation
	// ======================================================

	logs.Prepare()
	slog.Info("[✓] Logs handler ready")

	// ======================================================
	// Load blacklisted IPs
	// ======================================================

	middleware.LoadBlacklist()
	slog.Info("[✓] Blacklisted IPs loaded")

	// ======================================================
	// Prepare jobs channel
	// ======================================================

	jobsChannel := make(chan map[string]interface{}, 100)
	slog.Info("[✓] Jobs channel prepared")

	// ======================================================
	// Initialize logs collector
	// ======================================================

	cli, err := collector.GetClient()
	if err != nil {
		slog.Error("[✗] Failed to create logs collector", "error", err)
		panic(err)
	}
	defer cli.Close()

	// ======================================================
	// Check if collector is working
	// ======================================================

	if err = collector.CheckHealth(cli); err != nil {
		slog.Error("[✗] Logs collector health check failed", "error", err)
		panic(err)
	}
	slog.Info("[✓] Logs collector is healthy")

	// ======================================================
	// Start following container logs
	// ======================================================

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logEvents := make(chan collector.LogEvent, 256)
	go collector.Run(ctx, cli, logEvents)
	go func() {
		for event := range logEvents {
			slog.Info("container log",
				"level", event.Level,
				"container", event.Name,
				"stream", event.Stream,
				"time", event.Time,
				"message", event.Message,
			)
		}
	}()
	slog.Info("[✓] Log collector started")

	// ======================================================
	// Initialize Gin router
	// ======================================================

	r := gin.Default()
	slog.Info("[✓] Gin router initialized")

	// ======================================================
	// Health endpoint
	// ======================================================

	r.GET("/health", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// ======================================================
	// Protected API group
	// ======================================================

	api := r.Group("/api")
	api.Use(middleware.Middleware())
	{
		// ======================================================
		// Alerts endpoint
		// ======================================================

		api.POST("/alerts", func(c *gin.Context) {
			var job map[string]interface{}
			if err := c.BindJSON(&job); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid job data"})
				return
			}

			jobsChannel <- job

			c.JSON(http.StatusOK, gin.H{"status": "Job received"})
		})
	}

	// ======================================================
	// Start server
	// ======================================================

	go func() {
		<-ctx.Done()
		slog.Info("shutting down")
	}()

	slog.Info("[✓] Starting server")
	err = r.Run()
	if err != nil {
		slog.Error("[✗] Failed to start server", "error", err)
		return
	}
}
