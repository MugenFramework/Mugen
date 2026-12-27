package crypt

import (
	"encoding/hex"
	"testing"
)

func TestOperatorSessionKey_roundTrip(t *testing.T) {
	cPriv, cPub, err := OperatorKEXGenerate()
	if err != nil {
		t.Fatal(err)
	}
	sPriv, sPub, err := OperatorKEXGenerate()
	if err != nil {
		t.Fatal(err)
	}
	cKey, err := OperatorSessionKey(cPriv, sPub)
	if err != nil {
		t.Fatal(err)
	}
	sKey, err := OperatorSessionKey(sPriv, cPub)
	if err != nil {
		t.Fatal(err)
	}
	if string(cKey) != string(sKey) {
		t.Fatal("session keys differ")
	}
}

func TestOperatorWSAEAD_roundTrip(t *testing.T) {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	plain := []byte(`{"Head":{"Event":1}}`)
	frame, err := OperatorWSSeal(key, 1, plain)
	if err != nil {
		t.Fatal(err)
	}
	pt, seq, ok := OperatorWSOpen(key, frame, 0)
	if !ok || seq != 1 || string(pt) != string(plain) {
		t.Fatalf("open ok=%v seq=%d pt=%s", ok, seq, pt)
	}
	if _, _, ok := OperatorWSOpen(key, frame, 1); ok {
		t.Fatal("replay should fail")
	}
}

func TestDecodeOperatorKEXPublicKey(t *testing.T) {
	_, pub, err := OperatorKEXGenerate()
	if err != nil {
		t.Fatal(err)
	}
	got, err := DecodeOperatorKEXPublicKey(hex.EncodeToString(pub))
	if err != nil || len(got) != 32 {
		t.Fatal(err)
	}
}