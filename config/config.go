package config

import (
	"log/slog"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

const (
	DefaultPort           = "8081"
	DefaultGinMode        = "debug"
	DefaultDBFile         = "./logs.db"
	DefaultAlertMinLevel  = "error"
	DefaultAlertCooldown = "300"
)

// Load prepares process env:
//   - development: load .env from disk (full config including secrets OK)
//   - production (APP_ENV=production): never read .env; use defaults + runtime overrides
func Load() {
	if isProduction() {
		slog.Info("APP_ENV=production — skipping .env file")
	} else {
		if err := godotenv.Load(); err != nil {
			slog.Info("no .env loaded (using defaults / process env)", "reason", err.Error())
		} else {
			slog.Info("loaded .env (development)")
		}
	}

	setDefault("PORT", DefaultPort)
	setDefault("GIN_MODE", defaultGinMode())
	setDefault("DB_FILE", DefaultDBFile)
	setDefault("ALERT_MIN_LEVEL", DefaultAlertMinLevel)
	setDefault("ALERT_COOLDOWN", DefaultAlertCooldown)
}

func isProduction() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production")
}

func defaultGinMode() string {
	if isProduction() {
		return "release"
	}
	return DefaultGinMode
}

func setDefault(key, value string) {
	if strings.TrimSpace(os.Getenv(key)) == "" {
		_ = os.Setenv(key, value)
	}
}
