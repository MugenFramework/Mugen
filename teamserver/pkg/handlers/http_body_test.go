package handlers

import (
	"bytes"
	"strings"
	"testing"
)

func TestReadAgentHTTPBody_withinLimit(t *testing.T) {
	payload := bytes.Repeat([]byte("a"), 1024)
	got, err := readAgentHTTPBody(bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(payload) {
		t.Fatalf("len = %d", len(got))
	}
}

func TestReadAgentHTTPBody_overLimit(t *testing.T) {
	payload := bytes.Repeat([]byte("b"), int(MaxAgentHTTPBodyBytes)+1)
	_, err := readAgentHTTPBody(bytes.NewReader(payload))
	if err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("expected limit error, got %v", err)
	}
}