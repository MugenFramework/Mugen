package agent

import (
	"encoding/binary"
	"testing"

	"Mugen/pkg/common/parser"
)

func TestTenguInitWire_roundTrip(t *testing.T) {
	psk := bytesRepeat32(0x42)
	inner := make([]byte, 8)
	binary.BigEndian.PutUint32(inner[0:4], DEMON_INIT)

	sealed, err := TenguSealInitBody(psk, inner)
	if err != nil {
		t.Fatal(err)
	}
	if sealed[0] != TenguInitWireEncrypted {
		t.Fatal("version byte")
	}
	opened, ok := TenguOpenInitBody(psk, parser.NewParser(sealed))
	if !ok || opened.Length() < 4 {
		t.Fatal("open failed")
	}
	if binary.BigEndian.Uint32(opened.Buffer()[:4]) != DEMON_INIT {
		t.Fatal("command mismatch")
	}
	_, ok = TenguOpenInitBody(psk, parser.NewParser(inner))
	if !ok {
		t.Fatal("cleartext passthrough")
	}
}