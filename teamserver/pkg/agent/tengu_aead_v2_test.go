package agent

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	"Mugen/pkg/common/parser"

	"golang.org/x/crypto/chacha20"
)

func testTenguAgent(key []byte) *Agent {
	a := &Agent{Info: &AgentInfo{}}
	a.Encryption.ChaCha20Key = append([]byte(nil), key...)
	return a
}

func TestTenguAEADv2_goldenVectorFile(t *testing.T) {
	raw, err := os.ReadFile("testdata/tengu_aead_v2_golden.json")
	if err != nil {
		t.Fatalf("missing testdata (regenerate: go test -tags=writegolden -run TestWriteTenguAEADv2GoldenFile): %v", err)
	}
	var golden struct {
		KeyHex       string `json:"key_hex"`
		Seq          uint64 `json:"seq"`
		PlaintextHex string `json:"plaintext_hex"`
		FrameHex     string `json:"frame_hex"`
	}
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatal(err)
	}
	key, _ := hex.DecodeString(golden.KeyHex)
	wantFrame, _ := hex.DecodeString(golden.FrameHex)
	got, seq, ok := TenguAEADv2Open(key, wantFrame)
	if !ok || seq != golden.Seq {
		t.Fatalf("open golden seq=%d ok=%v", seq, ok)
	}
	wantPt, _ := hex.DecodeString(golden.PlaintextHex)
	if !bytes.Equal(got, wantPt) {
		t.Fatalf("pt %q want %q", got, wantPt)
	}
}

func TestTenguAEADv2_roundTrip(t *testing.T) {
	key := bytes.Repeat([]byte{0x11}, 32)
	payload := []byte("check-in body")

	frame, err := TenguAEADv2Seal(key, 1, payload)
	if err != nil {
		t.Fatal(err)
	}
	got, seq, ok := TenguAEADv2Open(key, frame)
	if !ok || seq != 1 || !bytes.Equal(got, payload) {
		t.Fatalf("open: ok=%v seq=%d got=%q", ok, seq, got)
	}
}

func TestTenguAEADv2_tamperFails(t *testing.T) {
	key := bytes.Repeat([]byte{0x22}, 32)
	frame, err := TenguAEADv2Seal(key, 1, []byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	frame[len(frame)-1] ^= 0xff
	if _, _, ok := TenguAEADv2Open(key, frame); ok {
		t.Fatal("tampered frame should fail open")
	}
}

func TestTenguDecryptInbound_replayRejected(t *testing.T) {
	key := bytes.Repeat([]byte{0x33}, 32)
	a := testTenguAgent(key)

	frame, err := TenguAEADv2Seal(key, 5, []byte{0, 0, 0, 1, 0, 0, 0, 2})
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := TenguDecryptInbound(a, parser.NewParser(frame)); !ok {
		t.Fatal("first frame")
	}
	if _, ok := TenguDecryptInbound(a, parser.NewParser(frame)); ok {
		t.Fatal("replay should fail")
	}
}

func TestTenguDecryptInbound_legacyWhenNonceStartsWithVersionByte(t *testing.T) {
	key := bytes.Repeat([]byte{0x99}, 32)
	plain := []byte{0, 0, 0, 1, 0, 0, 0, 9}
	nonce := make([]byte, 12)
	nonce[0] = TenguFrameAEADv2
	stream, err := chacha20.NewUnauthenticatedCipher(key, nonce)
	if err != nil {
		t.Fatal(err)
	}
	ct := make([]byte, len(plain))
	stream.XORKeyStream(ct, plain)
	legacy := append(nonce, ct...)

	a := testTenguAgent(key)
	out, ok := TenguDecryptInbound(a, parser.NewParser(legacy))
	if !ok {
		t.Fatal("legacy decrypt when nonce[0]==0x02")
	}
	if !bytes.HasPrefix(out.Buffer(), plain) {
		t.Fatalf("got %x", out.Buffer())
	}
	if a.TenguUsesAEAD {
		t.Fatal("should stay on legacy stream")
	}
}

func TestTenguDecryptInbound_legacyStreamUnchanged(t *testing.T) {
	key := bytes.Repeat([]byte{0x44}, 32)
	plain := []byte{0, 0, 0, 1, 0, 0, 0, 9}
	legacy, err := TenguEncrypt(key, plain)
	if err != nil {
		t.Fatal(err)
	}
	a := testTenguAgent(key)
	out, ok := TenguDecryptInbound(a, parser.NewParser(legacy))
	if !ok {
		t.Fatal("legacy decrypt")
	}
	if !bytes.HasPrefix(out.Buffer(), plain) {
		t.Fatalf("got %x", out.Buffer())
	}
	if a.TenguUsesAEAD {
		t.Fatal("legacy should not flip AEAD flag")
	}
}

func TestTenguEncryptOutbound_upgradesAfterAEAD(t *testing.T) {
	key := bytes.Repeat([]byte{0x77}, 32)
	a := testTenguAgent(key)
	a.TenguUsesAEAD = true

	frame, err := TenguEncryptOutbound(a, []byte("resp"))
	if err != nil || len(frame) < tenguAEADv2MinLen || frame[0] != TenguFrameAEADv2 {
		t.Fatalf("aead response: err=%v len=%d", err, len(frame))
	}
}

func FuzzTenguAEADv2Open_noPanic(f *testing.F) {
	key := bytes.Repeat([]byte{0x55}, 32)
	good, _ := TenguAEADv2Seal(key, 1, []byte("fuzz"))
	f.Add(good)
	f.Add([]byte{0x02, 0, 0, 0, 0, 0, 0, 0, 1})
	f.Add([]byte{0x00})
	f.Fuzz(func(t *testing.T, data []byte) {
		TenguAEADv2Open(key, data)
	})
}

func FuzzTenguDecrypt_noPanic(f *testing.F) {
	key := bytes.Repeat([]byte{0x66}, 32)
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12})
	f.Fuzz(func(t *testing.T, data []byte) {
		TenguDecrypt(key, parser.NewParser(data))
	})
}