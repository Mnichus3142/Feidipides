package middleware

import (
	"encoding/json"
	"os"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

var (
	requests = make(map[string]int)
	mu       sync.Mutex
)

var blacklistedIps = make(map[string]bool)

func LoadBlacklist() {
	content, err := os.ReadFile("blacklist.json")
	if err != nil {
		panic(err)
	}

	var data struct {
		BannedIps []string `json:"banned_ips"`
	}

	if err := json.Unmarshal(content, &data); err != nil {
		panic(err)
	}

	for _, ip := range data.BannedIps {
		blacklistedIps[ip] = true
	}
}

const requestsPerMinute = 60

func allowRequest(ip string) bool {
	mu.Lock()
	defer mu.Unlock()

	if requests[ip] >= requestsPerMinute {
		return false
	}

	if requests[ip] == 0 {
		time.AfterFunc(1*time.Minute, func() {
			mu.Lock()
			delete(requests, ip)
			mu.Unlock()
		})
	}

	requests[ip]++
	return true
}

func Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()

		if blacklistedIps[ip] {
			c.AbortWithStatus(403)
			return
		}

		if !allowRequest(ip) {
			c.AbortWithStatus(429)
			return
		}

		c.Next()
	}
}
