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
