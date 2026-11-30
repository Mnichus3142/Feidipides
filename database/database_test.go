package database

import (
	"context"
	"testing"
	"time"

	"github.com/Mnichus3142/Feidipides/collector"
	"github.com/stretchr/testify/require"
)

func TestInsertLogAndGetLogs(t *testing.T) {
	t.Setenv("DB_FILE", ":memory:")

	db, err := GetDB()
	require.NoError(t, err)
	defer db.Close()

	require.NoError(t, InsertLog(context.Background(), db, "testhost", collector.LogEvent{
		Time:        time.Date(2026, 11, 30, 21, 0, 0, 0, time.UTC),
		ContainerID: "abc123",
		Name:        "noise",
		Stream:      "stderr",
		Level:       "error",
		Message:     "ERROR boom",
	}))

	containers, err := ListContainers(context.Background(), db)
	require.NoError(t, err)
	require.Len(t, containers, 1)
	require.Equal(t, "noise", containers[0].Name)
	require.Equal(t, "abc123", containers[0].RuntimeID)

	rows, err := GetLogs(context.Background(), db, ListLogsFilter{
		Hostname: "testhost",
		Level:    "error",
		Limit:    10,
	})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, "noise", rows[0].ContainerName)
	require.Equal(t, "ERROR boom", rows[0].Message)
}

func TestInsertAlertAndGetByService(t *testing.T) {
	t.Setenv("DB_FILE", ":memory:")

	db, err := GetDB()
	require.NoError(t, err)
	defer db.Close()

	ts := time.Date(2026, 11, 30, 21, 0, 0, 0, time.UTC)
	require.NoError(t, InsertAlert(context.Background(), db, "testhost", AlertEvent{
		Time:    ts,
		Service: "billing-api",
		Level:   "error",
		Message: "payment failed",
	}))

	services, err := ListServices(context.Background(), db)
	require.NoError(t, err)
	require.Len(t, services, 1)
	require.Equal(t, "billing-api", services[0].Name)

	rows, err := GetLogs(context.Background(), db, ListLogsFilter{
		Service: "billing-api",
		Limit:   10,
	})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, "billing-api", rows[0].Service)
	require.Equal(t, "payment failed", rows[0].Message)
}

func TestServiceContainerLinkCRUD(t *testing.T) {
	t.Setenv("DB_FILE", ":memory:")

	db, err := GetDB()
	require.NoError(t, err)
	defer db.Close()

	serviceID, err := EnsureService(context.Background(), db, "billing-api")
	require.NoError(t, err)
	containerID, err := EnsureContainer(context.Background(), db, "noise", "runtime-1")
	require.NoError(t, err)

	link, err := CreateServiceContainerLink(context.Background(), db, serviceID, containerID)
	require.NoError(t, err)
	require.Equal(t, "billing-api", link.ServiceName)
	require.Equal(t, "noise", link.ContainerName)

	got, err := GetServiceContainerLink(context.Background(), db, link.ID)
	require.NoError(t, err)
	require.Equal(t, link.ID, got.ID)

	otherContainer, err := EnsureContainer(context.Background(), db, "other", "")
	require.NoError(t, err)
	updated, err := UpdateServiceContainerLink(context.Background(), db, link.ID, serviceID, otherContainer)
	require.NoError(t, err)
	require.Equal(t, "other", updated.ContainerName)

	require.NoError(t, DeleteServiceContainerLink(context.Background(), db, link.ID))
	_, err = GetServiceContainerLink(context.Background(), db, link.ID)
	require.Error(t, err)
}
