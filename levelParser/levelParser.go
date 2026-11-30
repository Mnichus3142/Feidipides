package levelParser

import (
	"encoding/json"
	"strings"
)

func mapToken(tok string) string {
	tok = strings.ToLower(strings.Trim(tok, "[]:(){},\"'"))
	switch tok {
	case "fatal", "panic", "critical":
		return "fatal"
	case "error", "err":
		return "error"
	case "warn", "warning":
		return "warn"
	case "debug", "trace":
		return "debug"
	case "info":
		return "info"
	default:
		return ""
	}
}

func Rank(level string) int {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "fatal":
		return 5
	case "error":
		return 4
	case "warn":
		return 3
	case "info":
		return 2
	case "debug":
		return 1
	default:
		return 0
	}
}

func levelRank(level string) int {
	return Rank(level)
}

func getOnlyLevel(msg string) string {
	best := "info"
	bestRank := levelRank(best)

	for _, tok := range strings.Fields(msg) {
		level := mapToken(tok)
		if level == "" {
			continue
		}
		if rank := levelRank(level); rank > bestRank {
			best = level
			bestRank = rank
		}
	}

	return best
}

func normalizeLevel(msg string) string {
	msg = strings.ToLower(strings.TrimSpace(msg))
	return getOnlyLevel(msg)
}

func LevelParser(msg string) string {
	msg = strings.TrimSpace(msg)

	if len(msg) > 0 && msg[0] == '{' {
		var payload map[string]any
		if err := json.Unmarshal([]byte(msg), &payload); err == nil {
			if level, ok := payload["level"].(string); ok && level != "" {
				return normalizeLevel(level)
			}
			if severity, ok := payload["severity"].(string); ok && severity != "" {
				return normalizeLevel(severity)
			}
		}
	}

	return normalizeLevel(msg)
}
