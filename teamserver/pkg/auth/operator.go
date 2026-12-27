package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/sha3"
)

const (
	operatorArgonTime    = 1
	operatorArgonMemory  = 64 * 1024
	operatorArgonThreads = 1
	operatorArgonKeyLen  = 32
	operatorArgonSaltLen = 16
)

// OperatorSha3Hex matches the Qt client login hash (SHA3-256, lowercase hex).
func OperatorSha3Hex(plaintext string) string {
	h := sha3.New256()
	_, _ = h.Write([]byte(plaintext))
	return hex.EncodeToString(h.Sum(nil))
}

// EncodeOperatorPasswordKDF stores Argon2id over the SHA3-256 digest of plaintext.
// Wire format from the client stays SHA3 hex; profile file no longer needs plaintext when PasswordKDF is set.
func EncodeOperatorPasswordKDF(plaintext string) (string, error) {
	digest := sha3.Sum256([]byte(plaintext))

	salt := make([]byte, operatorArgonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.IDKey(digest[:], salt, operatorArgonTime, operatorArgonMemory, operatorArgonThreads, operatorArgonKeyLen)
	return fmt.Sprintf("argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		operatorArgonMemory, operatorArgonTime, operatorArgonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	), nil
}

// VerifyOperatorLogin checks clientHashHex from the WebSocket login package.
func VerifyOperatorLogin(storedPlain, storedKDF, clientHashHex string) bool {
	if clientHashHex == "" {
		return false
	}
	if storedKDF != "" {
		return verifyOperatorKDF(storedKDF, clientHashHex)
	}
	if storedPlain == "" {
		return false
	}
	expected := OperatorSha3Hex(storedPlain)
	return subtle.ConstantTimeCompare([]byte(expected), []byte(clientHashHex)) == 1
}

func verifyOperatorKDF(encoded, clientHashHex string) bool {
	digest, err := hex.DecodeString(clientHashHex)
	if err != nil || len(digest) != 32 {
		return false
	}

	salt, want, ok := parseArgon2idRecord(encoded)
	if !ok {
		return false
	}

	got := argon2.IDKey(digest, salt, operatorArgonTime, operatorArgonMemory, operatorArgonThreads, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

func parseArgon2idRecord(encoded string) (salt, hash []byte, ok bool) {
	if !strings.HasPrefix(encoded, "argon2id$") {
		return nil, nil, false
	}
	parts := strings.Split(encoded, "$")
	if len(parts) != 5 {
		return nil, nil, false
	}

	var memory uint32
	var time uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[2], "m=%d,t=%d,p=%d", &memory, &time, &threads); err != nil {
		return nil, nil, false
	}
	if memory != operatorArgonMemory || time != operatorArgonTime || threads != operatorArgonThreads {
		return nil, nil, false
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil {
		return nil, nil, false
	}
	hash, err = base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return nil, nil, false
	}
	return salt, hash, true
}

// MustParseArgon2idForTest exposes parse success for tests.
func MustParseArgon2idForTest(encoded string) bool {
	_, _, ok := parseArgon2idRecord(encoded)
	return ok
}

// FormatProfilePasswordKDFLine helps operators migrate profiles.
func FormatProfilePasswordKDFLine(kdf string) string {
	return "PasswordKDF = " + strconv.Quote(kdf)
}