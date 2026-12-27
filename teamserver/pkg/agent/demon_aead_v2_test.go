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

func TestDemonAEADv2_tamperFails(t *testing.T) {
	key := bytesRepeat32(0x33)
	frame, err := TenguAEADv2Seal(key, 1, []byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	frame[len(frame)-1] ^= 0xff
	a := &Agent{}
	a.Encryption.AESKey = key
	if _, ok := DemonDecryptInbound(a, parser.NewParser(frame)); ok {
		t.Fatal("tampered frame should fail")
	}
}

func TestDemonDecryptInbound_replayRejected(t *testing.T) {
	key := bytesRepeat32(0x44)
	a := &Agent{}
	a.Encryption.AESKey = key
	frame, err := TenguAEADv2Seal(key, 5, []byte("ok"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := DemonDecryptInbound(a, parser.NewParser(frame)); !ok {
		t.Fatal("first frame")
	}
	if _, ok := DemonDecryptInbound(a, parser.NewParser(frame)); ok {
		t.Fatal("replay should fail")
	}
}

func bytesRepeat32(b byte) []byte {
	k := make([]byte, 32)
	for i := range k {
		k[i] = b
	}
	return k
}