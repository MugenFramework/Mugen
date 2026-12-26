package crypt

import (
	"bytes"
	"testing"
)

func TestDemonChaChaRoundtrip(t *testing.T) {
	key := bytes.Repeat([]byte{0x11}, 32)
	iv := make([]byte, 16)
	for i := 0; i < 12; i++ {
		iv[i] = byte(i)
	}
	iv[12], iv[13], iv[14], iv[15] = 0xFF, 'C', 'H', '2'

	plain := []byte("demon job payload")
	ct := DemonSessionXCrypt(plain, key, iv)
	if bytes.Equal(ct, plain) {
		t.Fatal("ciphertext should differ from plaintext")
	}
	pt := DemonSessionXCrypt(ct, key, iv)
	if !bytes.Equal(pt, plain) {
		t.Fatalf("roundtrip failed: got %q", pt)
	}
}

func TestDemonUsesChaChaMarker(t *testing.T) {
	iv := make([]byte, 16)
	iv[12], iv[13], iv[14], iv[15] = 0xFF, 'C', 'H', '2'
	if !DemonUsesChaCha20(iv) {
		t.Fatal("expected cha cha marker")
	}
	iv[13] = 'X'
	if DemonUsesChaCha20(iv) {
		t.Fatal("should not match bad marker")
	}
}