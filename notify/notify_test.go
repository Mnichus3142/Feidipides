package notify

import (
	"context"
	"encoding/json"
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

func TestAllowPrunesExpiredKeys(t *testing.T) {
	n := &Notifier{
		cooldown: time.Hour,
		lastSent: map[string]time.Time{
			"container|old|error|stale": time.Now().Add(-2 * time.Hour),
		},
	}

	ok := n.allow(Event{
		Kind:    "container",
		Source:  "noise",
		Level:   "error",
		Message: "fresh",
	})
	require.True(t, ok)
	_, stale := n.lastSent["container|old|error|stale"]
	require.False(t, stale)
	_, fresh := n.lastSent["container|noise|error|fresh"]
	require.True(t, fresh)
}

func TestDiscordDisablesMentions(t *testing.T) {
	var raw []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	err := NewDiscord(server.URL).Send(context.Background(), "hello @everyone")
	require.NoError(t, err)

	var payload struct {
		AllowedMentions struct {
			Parse []string `json:"parse"`
		} `json:"allowed_mentions"`
	}
	require.NoError(t, json.Unmarshal(raw, &payload))
	require.NotNil(t, payload.AllowedMentions.Parse)
	require.Empty(t, payload.AllowedMentions.Parse)
	require.Contains(t, string(raw), `"parse":[]`)
}
