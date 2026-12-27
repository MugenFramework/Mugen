package server

import (
	"testing"
	"time"
)

func TestOperatorIPFromAddr(t *testing.T) {
	if got := operatorIPFromAddr("203.0.113.5:44123"); got != "203.0.113.5" {
		t.Fatalf("ip = %q", got)
	}
	if got := operatorIPFromAddr("[2001:db8::1]:443"); got != "2001:db8::1" {
		t.Fatalf("ipv6 ip = %q", got)
	}
}

func TestOperatorAuthBackoff_successClears(t *testing.T) {
	b := newOperatorAuthBackoff()
	ip := "10.0.0.1"
	b.onFailure(ip)
	b.onSuccess(ip)

	b.mu.Lock()
	_, ok := b.entries[ip]
	b.mu.Unlock()
	if ok {
		t.Fatal("entry should be cleared after success")
	}
}

func TestOperatorAuthBackoff_exponentialDelay(t *testing.T) {
	b := newOperatorAuthBackoff()
	ip := "10.0.0.2"

	d1 := b.onFailure(ip)
	if d1 != operatorAuthBackoffBase {
		t.Fatalf("first delay = %v, want %v", d1, operatorAuthBackoffBase)
	}

	d2 := b.onFailure(ip)
	want2 := operatorAuthBackoffBase * 2
	if d2 != want2 {
		t.Fatalf("second delay = %v, want %v", d2, want2)
	}

	b.mu.Lock()
	until := b.entries[ip].blockedUntil
	b.mu.Unlock()
	if time.Until(until) <= 0 {
		t.Fatal("expected future blockedUntil")
	}
}

func TestOperatorAuthBackoff_decayResets(t *testing.T) {
	b := newOperatorAuthBackoff()
	ip := "10.0.0.3"
	b.onFailure(ip)

	b.mu.Lock()
	b.entries[ip].lastFailure = time.Now().Add(-operatorAuthBackoffDecay - time.Second)
	b.mu.Unlock()

	if b.waitBeforeAttempt(ip) != 0 {
		t.Fatal("expected decay to clear backoff without waiting")
	}
	b.mu.Lock()
	_, ok := b.entries[ip]
	b.mu.Unlock()
	if ok {
		t.Fatal("expected entry removed after decay idle")
	}
}