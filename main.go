package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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

	if err := config.Validate(); err != nil {
		slog.Error("[✗] Invalid configuration", "error", err)
		os.Exit(1)
	}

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

			notifier.NotifyAsync(context.WithoutCancel(ctx), notify.Event{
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
	proxies, err := config.TrustedProxies()
	if err != nil {
		slog.Error("[✗] Invalid TRUSTED_PROXIES", "error", err)
		os.Exit(1)
	}
	if err := r.SetTrustedProxies(proxies); err != nil {
		slog.Error("[✗] Failed to set trusted proxies", "error", err)
		os.Exit(1)
	}
	slog.Info("[✓] Gin router initialized")

	// ======================================================
	// Home and health
	// ======================================================

	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "Feidipides is running.\nHealth: /health\nAPI: /api (requires Authorization: Bearer token)\n")
	})

	r.GET("/health", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// ======================================================
	// Swagger UI
	// ======================================================

	if !config.Production() {
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
		slog.Info("[✓] Swagger UI ready", "url", "/swagger/index.html")
	}

	// ======================================================
	// Protected API group
	// ======================================================

	apiGroup := r.Group("/api")
	apiGroup.Use(middleware.RequireToken(), middleware.Middleware(), middleware.LimitBody())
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

	srv := &http.Server{
		Addr:              ":" + os.Getenv("PORT"),
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		<-ctx.Done()
		slog.Info("Shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			slog.Error("server shutdown", "error", err)
		}
	}()

	slog.Info("[✓] Starting server")
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("[✗] Failed to start server", "error", err)
		os.Exit(1)
	}
}
