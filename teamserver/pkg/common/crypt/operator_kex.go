package crypt

import (
	"crypto/ecdh"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"strings"

	"golang.org/x/crypto/hkdf"
)

const operatorKEXHKDFInfo = "mugen-operator-ws-v1"

// OperatorKEXGenerate generates an X25519 key pair (32-byte private, 32-byte public).
func OperatorKEXGenerate() (priv, pub []byte, err error) {
	curve := ecdh.X25519()
	k, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	return k.Bytes(), k.PublicKey().Bytes(), nil
}

// OperatorSessionKey derives a 32-byte WS session key from ECDH shared secret.
func OperatorSessionKey(localPriv, peerPub []byte) ([]byte, error) {
	curve := ecdh.X25519()
	priv, err := curve.NewPrivateKey(localPriv)
	if err != nil {
		return nil, err
	}
	pub, err := curve.NewPublicKey(peerPub)
	if err != nil {
		return nil, err
	}
	shared, err := priv.ECDH(pub)
	if err != nil {
		return nil, err
	}
	r := hkdf.New(sha256.New, shared, nil, []byte(operatorKEXHKDFInfo))
	out := make([]byte, 32)
	if _, err := io.ReadFull(r, out); err != nil {
		return nil, err
	}
	return out, nil
}

// DecodeOperatorKEXPublicKey parses a 64-char hex X25519 public key.
func DecodeOperatorKEXPublicKey(hexKey string) ([]byte, error) {
	hexKey = strings.TrimSpace(hexKey)
	if len(hexKey) != 64 {
		return nil, fmt.Errorf("operator kex: need 32-byte hex public key")
	}
	b, err := hex.DecodeString(hexKey)
	if err != nil {
		return nil, err
	}
	if len(b) != 32 {
		return nil, fmt.Errorf("operator kex: invalid public key length")
	}
	return b, nil
}