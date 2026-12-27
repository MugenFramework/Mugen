package handlers

import (
	"testing"
	"time"
)

func TestAgentIPRateLimiter_allow(t *testing.T) {
	t.Parallel()
	lim := newAgentIPRateLimiter(3)
	lim.window = time.Minute

	for i := 0; i < 3; i++ {
		if !lim.allow("10.0.0.1") {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}
	if lim.allow("10.0.0.1") {
		t.Fatal("fourth request should be blocked")
	}
	if !lim.allow("10.0.0.2") {
		t.Fatal("other IP should not share counter")
	}
}