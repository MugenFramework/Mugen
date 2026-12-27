//go:build writegolden

package agent

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func TestWriteTenguAEADv2GoldenFile(t *testing.T) {
	key := bytes.Repeat([]byte{0x11}, 32)
	pt := []byte("check-in body")
	frame, err := TenguAEADv2Seal(key, 1, pt)
	if err != nil {
		t.Fatal(err)
	}
	v := map[string]any{
		"description":   "Tengu AEAD v2 golden vector (teamserver chacha20poly1305)",
		"key_hex":       hex.EncodeToString(key),
		"seq":           uint64(1),
		"plaintext_hex": hex.EncodeToString(pt),
		"frame_hex":     hex.EncodeToString(frame),
	}
	enc, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll("testdata", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("testdata/tengu_aead_v2_golden.json", enc, 0644); err != nil {
		t.Fatal(err)
	}
}