package stream

import (
	"sync"

	"github.com/Mnichus3142/Feidipides/database"
)

type Kind string

const (
	KindContainer Kind = "container"
	KindService   Kind = "service"
)

type Event struct {
	Kind     Kind
	Hostname string
	Service  string
	Row      database.LogRow
}

type Filter struct {
	Kind     Kind
	Hostname string
	Service  string
	Level    string
}

const subscriberBuffer = 64

type Hub struct {
	mu   sync.RWMutex
	subs map[chan Event]Filter
}

func NewHub() *Hub {
	return &Hub{subs: make(map[chan Event]Filter)}
}

func (h *Hub) Subscribe(filter Filter) chan Event {
	ch := make(chan Event, subscriberBuffer)
	h.mu.Lock()
	h.subs[ch] = filter
	h.mu.Unlock()
	return ch
}

func (h *Hub) Unsubscribe(ch chan Event) {
	h.mu.Lock()
	if _, ok := h.subs[ch]; ok {
		delete(h.subs, ch)
		close(ch)
	}
	h.mu.Unlock()
}

func (h *Hub) Publish(event Event) {
	h.mu.RLock()
	var drop []chan Event
	for ch, filter := range h.subs {
		if !match(filter, event) {
			continue
		}
		select {
		case ch <- event:
		default:
			drop = append(drop, ch)
		}
	}
	h.mu.RUnlock()

	for _, ch := range drop {
		h.Unsubscribe(ch)
	}
}

func match(filter Filter, event Event) bool {
	if filter.Kind != event.Kind {
		return false
	}
	switch filter.Kind {
	case KindContainer:
		if filter.Hostname != "" && filter.Hostname != event.Hostname {
			return false
		}
	case KindService:
		if filter.Service != "" && filter.Service != event.Service {
			return false
		}
	}
	if filter.Level != "" && filter.Level != event.Row.Level {
		return false
	}
	return true
}
