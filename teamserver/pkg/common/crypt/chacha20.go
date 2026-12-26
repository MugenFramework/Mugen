package crypt

import (
	"golang.org/x/crypto/chacha20"
)

// XCryptBytesChaCha20 XOR-encrypts/decrypts with RFC 8439 ChaCha20 (counter 0).
func XCryptBytesChaCha20(data, key, nonce []byte) []byte {
	if len(data) == 0 || len(key) != 32 || len(nonce) < 12 {
		return data
	}
	out := make([]byte, len(data))
	stream, err := chacha20.NewUnauthenticatedCipher(key, nonce[:12])
	if err != nil {
		return data
	}
	stream.XORKeyStream(out, data)
	return out
}

// DemonUsesChaCha20 reports IV marker set by DEMON_USE_CHACHA20 builds (bytes 12..15 == 0xFF,"CH2").
func DemonUsesChaCha20(iv []byte) bool {
	return len(iv) >= 16 && iv[12] == 0xFF && iv[13] == 'C' && iv[14] == 'H' && iv[15] == '2'
}

// DemonSessionXCrypt applies Demon application-layer crypto (legacy AES-CTR or ChaCha20).
func DemonSessionXCrypt(data, key, iv []byte) []byte {
	if DemonUsesChaCha20(iv) {
		return XCryptBytesChaCha20(data, key, iv[:12])
	}
	return XCryptBytesAES256(data, key, iv)
}