package agent

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"

	"Mugen/pkg/common/parser"

	"golang.org/x/crypto/chacha20poly1305"
)

// TenguFrameAEADv2 marks ChaCha20-Poly1305 frames (teamserver + future Tengu implant).
// Layout: [version:1=0x02][seq:8 BE][nonce:12][ciphertext+tag:var]
const TenguFrameAEADv2 byte = 0x02

const tenguAEADv2MinLen = 1 + 8 + 12 + chacha20poly1305.Overhead

func tenguAEADv2AAD(versionSeq []byte) []byte {
	return versionSeq // version byte + 8-byte sequence
}

// TenguAEADv2Open verifies and decrypts a v2 frame. seq is taken from the frame header.
func TenguAEADv2Open(key, frame []byte) (plaintext []byte, seq uint64, ok bool) {
	if len(key) != 32 || len(frame) < tenguAEADv2MinLen || frame[0] != TenguFrameAEADv2 {
		return nil, 0, false
	}
	seq = binary.BigEndian.Uint64(frame[1:9])
	nonce := frame[9:21]
	box := frame[21:]
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, 0, false
	}
	pt, err := aead.Open(nil, nonce, box, tenguAEADv2AAD(frame[:9]))
	if err != nil {
		return nil, 0, false
	}
	return pt, seq, true
}

// TenguAEADv2Seal builds a v2 AEAD frame with monotonic seq supplied by caller.
func TenguAEADv2Seal(key []byte, seq uint64, plaintext []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("tengu aead: need 32-byte key")
	}
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, err
	}
	var header [1 + 8]byte
	header[0] = TenguFrameAEADv2
	binary.BigEndian.PutUint64(header[1:], seq)

	nonce := make([]byte, chacha20poly1305.NonceSize)
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}

	out := make([]byte, 0, len(header)+len(nonce)+len(plaintext)+chacha20poly1305.Overhead)
	out = append(out, header[:]...)
	out = append(out, nonce...)
	sealed := aead.Seal(nil, nonce, plaintext, tenguAEADv2AAD(header[:]))
	out = append(out, sealed...)
	return out, nil
}

// TenguDecryptInbound selects stream (legacy) or AEAD v2 based on frame version byte.
func TenguDecryptInbound(a *Agent, p *parser.Parser) (*parser.Parser, bool) {
	if a == nil || len(a.Encryption.ChaCha20Key) != 32 {
		return nil, false
	}
	raw := p.Buffer()
	// Legacy frames are [nonce:12][ciphertext]; nonce[0] can be 0x02 by chance and is not a version byte.
	if len(raw) >= tenguAEADv2MinLen && raw[0] == TenguFrameAEADv2 {
		if pt, seq, ok := TenguAEADv2Open(a.Encryption.ChaCha20Key, raw); ok {
			if seq <= a.TenguRecvSeq {
				return nil, false
			}
			a.TenguRecvSeq = seq
			a.TenguUsesAEAD = true
			return parser.NewParser(pt), true
		}
		if a.TenguUsesAEAD {
			return nil, false
		}
	}
	return TenguDecrypt(a.Encryption.ChaCha20Key, p)
}

// TenguEncryptOutbound replies with AEAD v2 when the session has upgraded via inbound v2.
func TenguEncryptOutbound(a *Agent, payload []byte) ([]byte, error) {
	if a != nil && a.TenguUsesAEAD {
		a.TenguSendSeq++
		return TenguAEADv2Seal(a.Encryption.ChaCha20Key, a.TenguSendSeq, payload)
	}
	return TenguEncrypt(a.Encryption.ChaCha20Key, payload)
}