package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSetDefaultsWithoutOverwriting(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("PORT", "")
	t.Setenv("GIN_MODE", "")
	t.Setenv("DB_FILE", "")
	t.Setenv("ALERT_MIN_LEVEL", "")
	t.Setenv("ALERT_COOLDOWN", "")
	t.Setenv("PORT_OVERRIDE_TEST", "skip")

	Load()

	require.Equal(t, DefaultPort, os.Getenv("PORT"))
	require.Equal(t, "release", os.Getenv("GIN_MODE"))
	require.Equal(t, DefaultDBFile, os.Getenv("DB_FILE"))
	require.Equal(t, DefaultAlertMinLevel, os.Getenv("ALERT_MIN_LEVEL"))
	require.Equal(t, DefaultAlertCooldown, os.Getenv("ALERT_COOLDOWN"))
}

func TestDefaultsDoNotOverrideExplicitValues(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("PORT", "9090")
	t.Setenv("DB_FILE", "/tmp/custom.db")
	t.Setenv("ALERT_MIN_LEVEL", "fatal")
	t.Setenv("ALERT_COOLDOWN", "10")
	t.Setenv("GIN_MODE", "debug")

	Load()

	require.Equal(t, "9090", os.Getenv("PORT"))
	require.Equal(t, "/tmp/custom.db", os.Getenv("DB_FILE"))
	require.Equal(t, "fatal", os.Getenv("ALERT_MIN_LEVEL"))
	require.Equal(t, "10", os.Getenv("ALERT_COOLDOWN"))
	require.Equal(t, "debug", os.Getenv("GIN_MODE"))
}

func TestValidateProductionRequiresToken(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("API_TOKEN", "")
	t.Setenv("TRUSTED_PROXIES", "")

	err := Validate()
	require.Error(t, err)
	require.Contains(t, err.Error(), "API_TOKEN")
}

func TestValidateProductionWithToken(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("API_TOKEN", "secret")
	t.Setenv("TRUSTED_PROXIES", "")

	require.NoError(t, Validate())
}

func TestValidateDevelopmentWithoutToken(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("API_TOKEN", "")
	t.Setenv("TRUSTED_PROXIES", "")

	require.NoError(t, Validate())
}

func TestTrustedProxiesRejectsInvalidEntry(t *testing.T) {
	t.Setenv("TRUSTED_PROXIES", "10.0.0.1,not-a-cidr")

	_, err := TrustedProxies()
	require.Error(t, err)
}

func TestTrustedProxiesParsesCIDRAndIP(t *testing.T) {
	t.Setenv("TRUSTED_PROXIES", "10.0.0.1, 192.168.0.0/16")

	got, err := TrustedProxies()
	require.NoError(t, err)
	require.Equal(t, []string{"10.0.0.1", "192.168.0.0/16"}, got)
}
