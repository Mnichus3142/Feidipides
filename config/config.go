package config

import (
	"fmt"
	"log/slog"
	"net"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

const (
	DefaultPort          = "8081"
	DefaultGinMode       = "debug"
	DefaultDBFile        = "./logs.db"
	DefaultAlertMinLevel = "error"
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

// Production reports whether APP_ENV is production.
func Production() bool {
	return isProduction()
}

// APIToken is the bearer secret for /api. Empty in development leaves the API open.
func APIToken() string {
	return strings.TrimSpace(os.Getenv("API_TOKEN"))
}

// Validate checks settings that must fail startup.
// Production requires API_TOKEN. TRUSTED_PROXIES, when set, must be IPs or CIDRs.
func Validate() error {
	if Production() && APIToken() == "" {
		return fmt.Errorf("API_TOKEN is required when APP_ENV=production")
	}
	if _, err := TrustedProxies(); err != nil {
		return err
	}
	return nil
}

// TrustedProxies returns nil when TRUSTED_PROXIES is empty, which means the
// connecting address is the client. Otherwise it returns the configured IPs and CIDRs.
func TrustedProxies() ([]string, error) {
	raw := strings.TrimSpace(os.Getenv("TRUSTED_PROXIES"))
	if raw == "" {
		return nil, nil
	}

	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("TRUSTED_PROXIES contains an empty entry")
		}
		if err := checkProxy(part); err != nil {
			return nil, err
		}
		out = append(out, part)
	}
	return out, nil
}

func checkProxy(value string) error {
	if strings.Contains(value, "/") {
		if _, _, err := net.ParseCIDR(value); err != nil {
			return fmt.Errorf("invalid TRUSTED_PROXIES entry %q", value)
		}
		return nil
	}
	if net.ParseIP(value) == nil {
		return fmt.Errorf("invalid TRUSTED_PROXIES entry %q", value)
	}
	return nil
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
