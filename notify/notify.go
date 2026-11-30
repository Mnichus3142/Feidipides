package notify

import (
	"context"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Mnichus3142/Feidipides/levelParser"
)

type Event struct {
	Source  string // container or service name
	Kind    string // "container" or "service"
	Level   string
	Message string
	Host    string
	Time    time.Time
}

const notifySlots = 32

type Notifier struct {
	discord  *Discord
	telegram *Telegram
	minLevel string
	cooldown time.Duration

	mu       sync.Mutex
	lastSent map[string]time.Time
	slots    chan struct{}
}

func NewFromEnv() *Notifier {
	cooldown := 5 * time.Minute
	if raw := strings.TrimSpace(os.Getenv("ALERT_COOLDOWN")); raw != "" {
		if secs, err := strconv.Atoi(raw); err == nil && secs >= 0 {
			cooldown = time.Duration(secs) * time.Second
		}
	}

	minLevel := strings.ToLower(strings.TrimSpace(os.Getenv("ALERT_MIN_LEVEL")))
	if minLevel == "" {
		minLevel = "error"
	}

	n := &Notifier{
		discord:  NewDiscord(os.Getenv("DISCORD_WEBHOOK_URL")),
		telegram: NewTelegram(os.Getenv("TELEGRAM_BOT_TOKEN"), os.Getenv("TELEGRAM_CHAT_ID")),
		minLevel: minLevel,
		cooldown: cooldown,
		lastSent: make(map[string]time.Time),
		slots:    make(chan struct{}, notifySlots),
	}

	if !n.Enabled() {
		slog.Info("notifications disabled (no Discord/Telegram config)")
	} else {
		slog.Info("notifications enabled",
			"discord", n.discord != nil,
			"telegram", n.telegram != nil,
			"min_level", n.minLevel,
			"cooldown_sec", int(n.cooldown.Seconds()),
		)
	}

	return n
}

func (n *Notifier) Enabled() bool {
	return n != nil && ((n.discord != nil) || (n.telegram != nil))
}

// NotifyAsync runs Notify without blocking the caller.
// At most notifySlots sends are in flight; further events are dropped.
func (n *Notifier) NotifyAsync(ctx context.Context, event Event) {
	if !n.Enabled() {
		return
	}
	select {
	case n.slots <- struct{}{}:
		go func() {
			defer func() { <-n.slots }()
			n.Notify(ctx, event)
		}()
	default:
		slog.Warn("notification dropped; too many in flight", "source", event.Source)
	}
}

func (n *Notifier) Notify(ctx context.Context, event Event) {
	if !n.Enabled() {
		return
	}
	if levelParser.Rank(event.Level) < levelParser.Rank(n.minLevel) {
		return
	}
	if !n.allow(event) {
		return
	}

	text := formatMessage(event)

	if n.discord != nil {
		if err := n.discord.Send(ctx, text); err != nil {
			slog.Warn("discord notify failed", "error", err)
		}
	}
	if n.telegram != nil {
		if err := n.telegram.Send(ctx, text); err != nil {
			slog.Warn("telegram notify failed", "error", err)
		}
	}
}

func (n *Notifier) allow(event Event) bool {
	key := strings.ToLower(event.Kind) + "|" + strings.ToLower(event.Source) + "|" +
		strings.ToLower(event.Level) + "|" + strings.TrimSpace(event.Message)

	n.mu.Lock()
	defer n.mu.Unlock()

	now := time.Now()
	for k, last := range n.lastSent {
		if now.Sub(last) >= n.cooldown {
			delete(n.lastSent, k)
		}
	}
	if last, ok := n.lastSent[key]; ok && now.Sub(last) < n.cooldown {
		return false
	}
	n.lastSent[key] = now
	return true
}

func formatMessage(event Event) string {
	when := event.Time.UTC().Format(time.RFC3339)
	var b strings.Builder
	b.WriteString("**[")
	b.WriteString(strings.ToUpper(event.Level))
	b.WriteString("]** ")
	b.WriteString(event.Kind)
	b.WriteString("=")
	b.WriteString(event.Source)
	if event.Host != "" {
		b.WriteString(" host=")
		b.WriteString(event.Host)
	}
	b.WriteString("\n")
	b.WriteString(when)
	b.WriteString("\n")
	b.WriteString(trimMessage(event.Message, 1500))
	return b.String()
}

func trimMessage(msg string, max int) string {
	msg = strings.TrimSpace(msg)
	if len(msg) <= max {
		return msg
	}
	return msg[:max] + "…"
}
