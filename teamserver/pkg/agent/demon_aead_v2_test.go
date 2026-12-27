package agent

import (
	"testing"

	"Mugen/pkg/common/parser"
)

func TestDemonAEADv2_roundTrip(t *testing.T) {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	a := &Agent{}
	a.Encryption.AESKey = key

	inner := []byte{0x01, 0x02, 0x03, 0x04}
	frame, err := TenguAEADv2Seal(key, 1, inner)
	if err != nil {
		t.Fatal(err)
	}
	p, ok := DemonDecryptInbound(a, parser.NewParser(frame))
	if !ok || !a.DemonUsesAEAD {
		t.Fatal("decrypt inbound")
	}
	if string(p.Buffer()) != string(inner) {
		t.Fatalf("plain = %x", p.Buffer())
	}
	out, err := DemonEncryptOutbound(a, []byte("jobs"))
	if err != nil || out[0] != TenguFrameAEADv2 {
		t.Fatalf("encrypt out=%x err=%v", out, err)
	}
}