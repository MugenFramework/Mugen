package handlers

import "testing"

func TestAgentRequestHeadersAddsHost(t *testing.T) {
	got := AgentRequestHeaders([]string{"X-Foo: bar"}, "cdn.example.com")
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[1] != "Host: cdn.example.com" {
		t.Fatalf("host header = %q", got[1])
	}
}

func TestAgentRequestHeadersSkipsDuplicateHost(t *testing.T) {
	got := AgentRequestHeaders([]string{"Host: already.set"}, "cdn.example.com")
	if len(got) != 1 || got[0] != "Host: already.set" {
		t.Fatalf("unexpected headers: %v", got)
	}
}