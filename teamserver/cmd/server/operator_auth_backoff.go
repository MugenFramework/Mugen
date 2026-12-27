package server

import (
	"net"
	"sync"
	"time"
)

const (
	operatorAuthBackoffBase   = time.Second
	operatorAuthBackoffMax    = 15 * time.Minute
	operatorAuthBackoffDecay  = 30 * time.Minute
	operatorAuthBackoffMaxPow = 10
)

type operatorAuthBackoffEntry struct {
	failures    int
	blockedUntil time.Time
	lastFailure time.Time
}

// operatorAuthBackoff tracks failed operator WebSocket logins per source IP (memory-only).
type operatorAuthBackoff struct {
	mu      sync.Mutex
	entries map[string]*operatorAuthBackoffEntry
}

func newOperatorAuthBackoff() *operatorAuthBackoff {
	return &operatorAuthBackoff{
		entries: make(map[string]*operatorAuthBackoffEntry),
	}
}

func operatorIPFromAddr(remote string) string {
	if host, _, err := net.SplitHostPort(remote); err == nil {
		return host
	}
	return remote
}

// waitBeforeAttempt sleeps until the IP is allowed to try again; returns duration waited.
func (b *operatorAuthBackoff) waitBeforeAttempt(ip string) time.Duration {
	if ip == "" {
		return 0
	}

	b.mu.Lock()
	entry := b.entries[ip]
	if entry == nil {
		b.mu.Unlock()
		return 0
	}

	now := time.Now()
	if now.Sub(entry.lastFailure) > operatorAuthBackoffDecay {
		delete(b.entries, ip)
		b.mu.Unlock()
		return 0
	}

	wait := time.Until(entry.blockedUntil)
	b.mu.Unlock()

	if wait > 0 {
		time.Sleep(wait)
		return wait
	}
	return 0
}

func (b *operatorAuthBackoff) onSuccess(ip string) {
	if ip == "" {
		return
	}
	b.mu.Lock()
	delete(b.entries, ip)
	b.mu.Unlock()
}

func (b *operatorAuthBackoff) onFailure(ip string) time.Duration {
	if ip == "" {
		return 0
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()
	entry := b.entries[ip]
	if entry == nil {
		entry = &operatorAuthBackoffEntry{}
		b.entries[ip] = entry
	}

	entry.failures++
	entry.lastFailure = now

	shift := entry.failures - 1
	if shift > operatorAuthBackoffMaxPow {
		shift = operatorAuthBackoffMaxPow
	}
	delay := operatorAuthBackoffBase * time.Duration(1<<shift)
	if delay > operatorAuthBackoffMax {
		delay = operatorAuthBackoffMax
	}
	entry.blockedUntil = now.Add(delay)
	return delay
}