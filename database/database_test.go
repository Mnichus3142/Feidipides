package database

import (
	"context"
	"testing"
	"time"

	"github.com/Mnichus3142/Feidipides/collector"
	"github.com/stretchr/testify/require"
)

func TestInsertLog(t *testing.T) {
	t.Setenv("DB_FILE", ":memory:")

	db, err := GetDB()
	require.NoError(t, err)
	defer db.Close()

	err = InsertLog(context.Background(), db, "testhost", collector.LogEvent{
		Time:        time.Now().UTC(),
		ContainerID: "abc123",
		Name:        "noise",
		Stream:      "stderr",
		Level:       "error",
		Message:     "ERROR boom",
	})
	require.NoError(t, err)

	var hostname string
	require.NoError(t, db.QueryRow(
		`SELECT hostname FROM logs WHERE level = ?`, "error",
	).Scan(&hostname))
	require.Equal(t, "testhost", hostname)
}

func TestInsertAlert(t *testing.T) {
	t.Setenv("DB_FILE", ":memory:")

	db, err := GetDB()
	require.NoError(t, err)
	defer db.Close()

	ts := time.Date(2026, 11, 30, 21, 0, 0, 0, time.UTC)
	err = InsertAlert(context.Background(), db, "testhost", AlertEvent{
		Time:    ts,
		Service: "billing-api",
		Level:   "error",
		Message: "payment failed",
	})
	require.NoError(t, err)

	var (
		gotHost    string
		gotService string
		gotTS      string
	)
	require.NoError(t, db.QueryRow(
		`SELECT hostname, service, ts FROM alerts WHERE message = ?`, "payment failed",
	).Scan(&gotHost, &gotService, &gotTS))
	require.Equal(t, "testhost", gotHost)
	require.Equal(t, "billing-api", gotService)
	require.Equal(t, ts.Format(time.RFC3339Nano), gotTS)

	var logsCount int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM logs`).Scan(&logsCount))
	require.Equal(t, 0, logsCount)
}
