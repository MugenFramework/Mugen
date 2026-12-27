package crypt

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"

	"golang.org/x/crypto/chacha20poly1305"
)

// OperatorWSFrameAEAD is the version byte for operator WebSocket AEAD envelopes.
const OperatorWSFrameAEAD byte = 0x02

const operatorWSMinLen = 1 + 8 + 12 + chacha20poly1305.Overhead

// OperatorWSOpen decrypts an operator WS frame and returns seq from the header.
func OperatorWSOpen(key, frame []byte, lastSeq uint64) (plaintext []byte, seq uint64, ok bool) {
	if len(key) != 32 || len(frame) < operatorWSMinLen || frame[0] != OperatorWSFrameAEAD {
		return nil, 0, false
	}
	seq = binary.BigEndian.Uint64(frame[1:9])
	if seq <= lastSeq {
		return nil, 0, false
	}
	nonce := frame[9:21]
	box := frame[21:]
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, 0, false
	}
	pt, err := aead.Open(nil, nonce, box, frame[:9])
	if err != nil {
		return nil, 0, false
	}
	return pt, seq, true
}

// OperatorWSSeal builds an authenticated frame with the given send sequence.
func OperatorWSSeal(key []byte, seq uint64, plaintext []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("operator ws aead: need 32-byte key")
	}
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, err
	}
	var header [1 + 8]byte
	header[0] = OperatorWSFrameAEAD
	binary.BigEndian.PutUint64(header[1:], seq)

	nonce := make([]byte, chacha20poly1305.NonceSize)
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	out := make([]byte, 0, len(header)+len(nonce)+len(plaintext)+chacha20poly1305.Overhead)
	out = append(out, header[:]...)
	out = append(out, nonce...)
	sealed := aead.Seal(nil, nonce, plaintext, header[:])
	out = append(out, sealed...)
	return out, nil
}