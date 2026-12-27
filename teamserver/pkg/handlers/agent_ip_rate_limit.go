package handlers

import (
	"net"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// AgentIPRateLimitPerMinute caps agent callback POSTs per source IP (memory-only, fixed window).
const AgentIPRateLimitPerMinute = 180

type agentIPRateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	entries map[string]*agentIPRateWindow
}

type agentIPRateWindow struct {
	count int
	reset time.Time
}

func newAgentIPRateLimiter(limitPerMinute int) *agentIPRateLimiter {
	if limitPerMinute < 1 {
		limitPerMinute = AgentIPRateLimitPerMinute
	}
	return &agentIPRateLimiter{
		limit:   limitPerMinute,
		window:  time.Minute,
		entries: make(map[string]*agentIPRateWindow),
	}
}

func (l *agentIPRateLimiter) allow(ip string) bool {
	ip = strings.TrimSpace(ip)
	if ip == "" || l == nil {
		return true
	}

	now := time.Now()

	l.mu.Lock()
	defer l.mu.Unlock()

	w := l.entries[ip]
	if w == nil || now.After(w.reset) {
		l.entries[ip] = &agentIPRateWindow{count: 1, reset: now.Add(l.window)}
		return true
	}
	if w.count >= l.limit {
		return false
	}
	w.count++
	return true
}

// listenerClientIP returns the client IP for agent listener rate limits and callbacks.
func listenerClientIP(ctx *gin.Context, behindRedir bool) string {
	if behindRedir {
		xff := strings.TrimSpace(ctx.Request.Header.Get("X-Forwarded-For"))
		if xff != "" {
			if i := strings.Index(xff, ","); i >= 0 {
				return strings.TrimSpace(xff[:i])
			}
			return xff
		}
	}
	host, _, err := net.SplitHostPort(ctx.Request.RemoteAddr)
	if err == nil {
		return host
	}
	return strings.Split(ctx.Request.RemoteAddr, ":")[0]
}