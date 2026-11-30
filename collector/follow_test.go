package collector

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSplitTimestamp(t *testing.T) {
	ts, msg := splitTimestamp("2024-01-02T03:04:05.123456789Z hello world")
	require.False(t, ts.IsZero())
	assert.Equal(t, "hello world", msg)
	assert.Equal(t, 2024, ts.UTC().Year())
}

func TestSplitTimestamp_NoTimestamp(t *testing.T) {
	before := time.Now().UTC().Add(-time.Second)
	ts, msg := splitTimestamp("plain line")
	assert.Equal(t, "plain line", msg)
	assert.False(t, ts.Before(before))
}

func TestShouldIgnore(t *testing.T) {
	assert.True(t, shouldIgnore("feidipides"))
	assert.True(t, shouldIgnore("Feidipides-api"))
	assert.False(t, shouldIgnore("noise"))
}

func TestFollowLogs_RequiresDaemon(t *testing.T) {
	cli, err := GetClient()
	if err != nil {
		t.Skipf("no docker/podman client: %v", err)
	}
	defer cli.Close()

	if err := CheckHealth(cli); err != nil {
		t.Skipf("daemon unavailable: %v", err)
	}

	containers, err := GetContainers(cli)
	require.NoError(t, err)
	if len(containers) == 0 {
		t.Skip("no running containers to follow")
	}

	ctr := containers[0]
	name := containerName(ctr)
	out := make(chan LogEvent, 32)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err = FollowLogs(ctx, cli, ctr.ID, name, out)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}
