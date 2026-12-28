package agent

import (
	"encoding/binary"
	"testing"

	"Mugen/pkg/common/parser"
)

func TestParseTenguSessionMeta(t *testing.T) {
	var raw []byte
	putStr := func(s string) {
		raw = append(raw, beU32(uint32(len(s)))...)
		raw = append(raw, []byte(s)...)
	}
	putStr("host1")
	putStr("alice")
	putStr("10.0.0.1")
	putStr("Linux")
	putStr("tengu")
	raw = append(raw, beU32(4242)...)
	raw = append(raw, beU32(5)...)
	raw = append(raw, beU32(20)...)

	p := parser.NewParser(raw)
	h, u, ip, os, proc, pid, sleep, jitter, ok := parseTenguSessionMeta(p)
	if !ok {
		t.Fatal("parseTenguSessionMeta failed")
	}
	if h != "host1" || u != "alice" || ip != "10.0.0.1" || os != "Linux" || proc != "tengu" {
		t.Fatalf("unexpected strings: %q %q %q %q %q", h, u, ip, os, proc)
	}
	if pid != 4242 || sleep != 5 || jitter != 20 {
		t.Fatalf("unexpected ints: pid=%d sleep=%d jitter=%d", pid, sleep, jitter)
	}
}

func beU32(v uint32) []byte {
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, v)
	return b
}