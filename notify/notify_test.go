package notify

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCooldown(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	n := &Notifier{
		discord:  NewDiscord(server.URL),
		minLevel: "error",
		cooldown: time.Hour,
		lastSent: make(map[string]time.Time),
	}

	event := Event{
		Source:  "noise",
		Kind:    "container",
		Level:   "error",
		Message: "ERROR boom",
		Time:    time.Now().UTC(),
	}

	n.Notify(context.Background(), event)
	n.Notify(context.Background(), event)
	require.Equal(t, int32(1), hits.Load())
}

func TestBelowMinLevelSkipped(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	n := &Notifier{
		discord:  NewDiscord(server.URL),
		minLevel: "error",
		cooldown: time.Minute,
		lastSent: make(map[string]time.Time),
	}

	n.Notify(context.Background(), Event{
		Source:  "noise",
		Kind:    "container",
		Level:   "info",
		Message: "ok",
		Time:    time.Now().UTC(),
	})
	require.Equal(t, int32(0), hits.Load())
}
