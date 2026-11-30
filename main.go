package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/Mnichus3142/Feidipides/api"
	"github.com/Mnichus3142/Feidipides/collector"
	"github.com/Mnichus3142/Feidipides/config"
	"github.com/Mnichus3142/Feidipides/database"
	_ "github.com/Mnichus3142/Feidipides/docs"
	"github.com/Mnichus3142/Feidipides/logs"
	"github.com/Mnichus3142/Feidipides/middleware"
	"github.com/Mnichus3142/Feidipides/notify"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           Feidipides API
// @version         1.0
// @description     Aggregator for container logs and external service alerts.
// @BasePath        /

func main() {
	// ======================================================
	// Config (.env only in development; defaults + overrides always)
	// ======================================================

	config.Load()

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
	// Initialize DB
	// ======================================================

	db, err := database.GetDB()
	if err != nil {
		slog.Error("[✗] Failed to connect to database", "error", err)
		return
	}
	defer db.Close()
	slog.Info("[✓] Database ready")

	// ======================================================
	// Resolve hostname
	// ======================================================

	hostname, err := os.Hostname()
	if err != nil {
		slog.Error("[✗] Failed to get hostname", "error", err)
		return
	}
	slog.Info("[✓] Hostname resolved", "hostname", hostname)

	// ======================================================
	// Notifications (Discord / Telegram)
	// ======================================================

	notifier := notify.NewFromEnv()
	slog.Info("[✓] Notifier ready")

	// ======================================================
	// Initialize logs collector
	// ======================================================

	cli, err := collector.GetClient()
	if err != nil {
		slog.Error("[✗] Failed to create logs collector", "error", err)
		return
	}
	defer cli.Close()

	// ======================================================
	// Check if collector is working
	// ======================================================

	if err = collector.CheckHealth(cli); err != nil {
		slog.Error("[✗] Logs collector health check failed", "error", err)
		return
	}
	slog.Info("[✓] Logs collector is healthy")

	// ======================================================
	// Start following container logs and save into DB
	// ======================================================

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logEvents := make(chan collector.LogEvent, 256)
	go collector.Run(ctx, cli, logEvents)
	go func() {
		for event := range logEvents {
			if err := database.InsertLog(ctx, db, hostname, event); err != nil {
				slog.Error("failed to save log", "error", err, "container", event.Name)
				continue
			}

			go notifier.Notify(context.WithoutCancel(ctx), notify.Event{
				Source:  event.Name,
				Kind:    "container",
				Level:   event.Level,
				Message: event.Message,
				Host:    hostname,
				Time:    event.Time,
			})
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
	// Swagger UI
	// ======================================================

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	slog.Info("[✓] Swagger UI ready", "url", "/swagger/index.html")

	// ======================================================
	// Protected API group
	// ======================================================

	apiGroup := r.Group("/api")
	apiGroup.Use(middleware.Middleware())
	{
		// ======================================================
		// Alerts / logs
		// ======================================================

		apiGroup.POST("/alerts", api.PostAlerts(db, hostname, notifier))
		apiGroup.GET("/logs", api.GetLogs(db))

		// ======================================================
		// Catalog
		// ======================================================

		apiGroup.GET("/containers", api.ListContainers(db))
		apiGroup.GET("/services", api.ListServices(db))

		// ======================================================
		// Service ↔ container links (CRUD)
		// ======================================================

		apiGroup.GET("/service-containers", api.ListServiceContainerLinks(db))
		apiGroup.GET("/service-containers/:id", api.GetServiceContainerLink(db))
		apiGroup.POST("/service-containers", api.CreateServiceContainerLink(db))
		apiGroup.PUT("/service-containers/:id", api.UpdateServiceContainerLink(db))
		apiGroup.DELETE("/service-containers/:id", api.DeleteServiceContainerLink(db))
	}

	// ======================================================
	// Start server
	// ======================================================

	go func() {
		<-ctx.Done()
		slog.Info("Shutting down")
	}()

	slog.Info("[✓] Starting server")
	err = r.Run()
	if err != nil {
		slog.Error("[✗] Failed to start server", "error", err)
		return
	}
}
