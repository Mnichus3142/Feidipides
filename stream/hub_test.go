package stream

import (
	"testing"
	"time"

	"github.com/Mnichus3142/Feidipides/database"
	"github.com/stretchr/testify/require"
)

func TestHub_FiltersByHostnameAndLevel(t *testing.T) {
	hub := NewHub()
	ch := hub.Subscribe(Filter{Kind: KindContainer, Hostname: "host-a", Level: "error"})
	defer hub.Unsubscribe(ch)

	hub.Publish(Event{
		Kind:     KindContainer,
		Hostname: "host-a",
		Row:      database.LogRow{Level: "info", Message: "skip"},
	})
	hub.Publish(Event{
		Kind:     KindContainer,
		Hostname: "host-b",
		Row:      database.LogRow{Level: "error", Message: "wrong host"},
	})
	hub.Publish(Event{
		Kind:     KindContainer,
		Hostname: "host-a",
		Row:      database.LogRow{Level: "error", Message: "keep", ContainerName: "c1"},
	})

	select {
	case ev := <-ch:
		require.Equal(t, "keep", ev.Row.Message)
		require.Equal(t, "c1", ev.Row.ContainerName)
	case <-time.After(time.Second):
		t.Fatal("expected matching event")
	}

	select {
	case <-ch:
		t.Fatal("unexpected extra event")
	case <-time.After(50 * time.Millisecond):
	}
}

func TestHub_FiltersByService(t *testing.T) {
	hub := NewHub()
	ch := hub.Subscribe(Filter{Kind: KindService, Service: "billing-api"})
	defer hub.Unsubscribe(ch)

	hub.Publish(Event{
		Kind:    KindService,
		Service: "other",
		Row:     database.LogRow{Service: "other", Level: "error", Message: "no"},
	})
	hub.Publish(Event{
		Kind:    KindService,
		Service: "billing-api",
		Row:     database.LogRow{Service: "billing-api", Level: "error", Message: "yes"},
	})

	select {
	case ev := <-ch:
		require.Equal(t, "yes", ev.Row.Message)
	case <-time.After(time.Second):
		t.Fatal("expected matching event")
	}
}

func TestHub_DropsSlowSubscriber(t *testing.T) {
	hub := NewHub()
	ch := hub.Subscribe(Filter{Kind: KindContainer, Hostname: "h"})

	for i := 0; i < subscriberBuffer+5; i++ {
		hub.Publish(Event{
			Kind:     KindContainer,
			Hostname: "h",
			Row:      database.LogRow{Level: "info", Message: "flood"},
		})
	}

	deadline := time.After(time.Second)
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("slow subscriber channel should be closed")
		}
	}
}
