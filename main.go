package main

import (
	"log/slog"
	"net/http"

	"github.com/Mnichus3142/Feidipides/collector"
	"github.com/Mnichus3142/Feidipides/middleware"
	"github.com/gin-gonic/gin"

	"github.com/Mnichus3142/Feidipides/logs"
)

func main() {
	// ======================================================
	// Logs preparation
	// ======================================================

	logs.Prepare()
	slog.Info("Logs handler ready")

	// ======================================================
	// Load blacklisted IPs
	// ======================================================

	middleware.LoadBlacklist()
	slog.Info("Blacklisted IPs loaded")

	// ======================================================
	// Prepare jobs channel
	// ======================================================

	jobsChannel := make(chan map[string]interface{}, 100)
	slog.Info("Jobs channel prepared")

	// ======================================================
	// Initialize logs collector
	// ======================================================

	cli, err := collector.GetClient()
	if err != nil {
		slog.Error("Failed to create logs collector", "error", err)
		panic(err)
	}

	// ======================================================
	// Check if collecor is working
	// ======================================================

	if err = collector.CheckHealth(cli); err != nil {
		slog.Error("Logs collector health check failed", "error", err)
		panic(err)
	}
	slog.Info("Logs collector is healthy")

	collector.GetContainers(cli)

	// ======================================================
	// Initialize Gin router
	// ======================================================

	r := gin.Default()
	slog.Info("Gin router initialized")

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

			//println("Received job:", jobsChannel)

			c.JSON(http.StatusOK, gin.H{"status": "Job received"})
		})
	}

	// ======================================================
	// Start server
	// ======================================================

	slog.Info("Starting server")
	err = r.Run()
	if err != nil {
		slog.Error("Failed to start server", "error", err)
		return
	}
}
