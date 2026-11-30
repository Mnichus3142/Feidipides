package collector

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/moby/moby/client"
)

const discoverInterval = 5 * time.Second

func Run(ctx context.Context, cli *client.Client, out chan<- LogEvent) {
	type followHandle struct {
		cancel context.CancelFunc
	}

	tracked := make(map[string]followHandle)
	var mu sync.Mutex

	startFollow := func(id, name string) {
		mu.Lock()
		defer mu.Unlock()
		if _, ok := tracked[id]; ok {
			return
		}

		followCtx, cancel := context.WithCancel(ctx)
		tracked[id] = followHandle{cancel: cancel}

		go func() {
			slog.Info("following container logs", "id", shortID(id), "name", name)
			err := FollowLogs(followCtx, cli, id, name, out)
			if err != nil && followCtx.Err() == nil {
				slog.Warn("log follow ended", "id", shortID(id), "name", name, "error", err)
			} else {
				slog.Info("stopped following container", "id", shortID(id), "name", name)
			}

			mu.Lock()
			delete(tracked, id)
			mu.Unlock()
		}()
	}

	stopFollow := func(id string) {
		mu.Lock()
		h, ok := tracked[id]
		if ok {
			delete(tracked, id)
		}
		mu.Unlock()
		if ok {
			h.cancel()
		}
	}

	syncOnce := func() {
		containers, err := GetContainers(cli)
		if err != nil {
			slog.Warn("container list failed", "error", err)
			return
		}

		alive := make(map[string]struct{}, len(containers))
		for _, ctr := range containers {
			name := containerName(ctr)
			if shouldIgnore(name) {
				continue
			}
			alive[ctr.ID] = struct{}{}
			startFollow(ctr.ID, name)
		}

		mu.Lock()
		var stale []string
		for id := range tracked {
			if _, ok := alive[id]; !ok {
				stale = append(stale, id)
			}
		}
		mu.Unlock()

		for _, id := range stale {
			stopFollow(id)
		}
	}

	syncOnce()

	ticker := time.NewTicker(discoverInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			mu.Lock()
			for id, h := range tracked {
				h.cancel()
				delete(tracked, id)
			}
			mu.Unlock()
			return
		case <-ticker.C:
			syncOnce()
		}
	}
}

func shouldIgnore(name string) bool {
	n := strings.ToLower(name)
	return n == "feidipides" || strings.HasPrefix(n, "feidipides-")
}

func shortID(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}
