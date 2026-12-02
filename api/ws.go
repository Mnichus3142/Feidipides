package api

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Mnichus3142/Feidipides/stream"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var wsUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

func StreamLogs(hub *stream.Hub) gin.HandlerFunc {
	return streamWS(hub, stream.KindContainer)
}

func StreamAlerts(hub *stream.Hub) gin.HandlerFunc {
	return streamWS(hub, stream.KindService)
}

func streamWS(hub *stream.Hub, kind stream.Kind) gin.HandlerFunc {
	return func(c *gin.Context) {
		hostname := strings.TrimSpace(c.Query("hostname"))
		service := strings.TrimSpace(c.Query("service"))
		level := strings.TrimSpace(c.Query("level"))

		switch kind {
		case stream.KindContainer:
			if hostname == "" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "hostname is required"})
				return
			}
		case stream.KindService:
			if service == "" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "service is required"})
				return
			}
		}

		conn, err := wsUpgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			slog.Error("websocket upgrade failed", "error", err)
			return
		}
		defer conn.Close()

		filter := stream.Filter{
			Kind:     kind,
			Hostname: hostname,
			Service:  service,
			Level:    level,
		}
		ch := hub.Subscribe(filter)
		defer hub.Unsubscribe(ch)

		done := make(chan struct{})
		go func() {
			defer close(done)
			for {
				if _, _, err := conn.ReadMessage(); err != nil {
					return
				}
			}
		}()

		pingTicker := time.NewTicker(30 * time.Second)
		defer pingTicker.Stop()

		for {
			select {
			case <-done:
				return
			case <-c.Request.Context().Done():
				return
			case <-pingTicker.C:
				_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
					return
				}
			case event, ok := <-ch:
				if !ok {
					return
				}
				_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if err := conn.WriteJSON(event.Row); err != nil {
					return
				}
			}
		}
	}
}
