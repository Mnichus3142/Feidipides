package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Mnichus3142/Feidipides/database"
	"github.com/Mnichus3142/Feidipides/stream"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

func TestStreamLogs_RequiresHostname(t *testing.T) {
	gin.SetMode(gin.TestMode)
	hub := stream.NewHub()
	router := gin.New()
	router.GET("/api/ws/logs", StreamLogs(hub))

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/ws/logs", nil))
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Contains(t, rec.Body.String(), "hostname is required")
}

func TestStreamAlerts_RequiresService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	hub := stream.NewHub()
	router := gin.New()
	router.GET("/api/ws/alerts", StreamAlerts(hub))

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/ws/alerts", nil))
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Contains(t, rec.Body.String(), "service is required")
}

func TestStreamLogs_ReceivesPublishedEvent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	hub := stream.NewHub()
	router := gin.New()
	router.GET("/api/ws/logs", StreamLogs(hub))

	srv := httptest.NewServer(router)
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/ws/logs?hostname=testhost"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	require.NoError(t, err)
	defer conn.Close()

	row := waitForWSRow(t, conn, hub, stream.Event{
		Kind:     stream.KindContainer,
		Hostname: "testhost",
		Row: database.LogRow{
			Timestamp:     time.Now().UTC().Format(time.RFC3339Nano),
			ContainerName: "noise",
			Level:         "error",
			Message:       "boom",
		},
	})
	require.Equal(t, "noise", row.ContainerName)
	require.Equal(t, "error", row.Level)
	require.Equal(t, "boom", row.Message)
}

func TestStreamAlerts_ReceivesPublishedEvent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	hub := stream.NewHub()
	router := gin.New()
	router.GET("/api/ws/alerts", StreamAlerts(hub))

	srv := httptest.NewServer(router)
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/ws/alerts?service=billing-api"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	require.NoError(t, err)
	defer conn.Close()

	row := waitForWSRow(t, conn, hub, stream.Event{
		Kind:    stream.KindService,
		Service: "billing-api",
		Row: database.LogRow{
			Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
			Service:   "billing-api",
			Level:     "error",
			Message:   "payment failed",
		},
	})
	require.Equal(t, "billing-api", row.Service)
	require.Equal(t, "payment failed", row.Message)
}

func waitForWSRow(t *testing.T, conn *websocket.Conn, hub *stream.Hub, event stream.Event) database.LogRow {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		hub.Publish(event)
		_ = conn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
		_, data, err := conn.ReadMessage()
		if err == nil {
			var row database.LogRow
			require.NoError(t, json.Unmarshal(data, &row))
			return row
		}
		if time.Now().After(deadline) {
			t.Fatalf("did not receive websocket event: %v", err)
		}
	}
}
