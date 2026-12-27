package certs

import "strings"

// NormalizeFingerprint uppercases and trims a SHA-256 cert fingerprint (colon-separated).
func NormalizeFingerprint(fp string) string {
	return strings.ToUpper(strings.TrimSpace(fp))
}

// FingerprintMatch reports whether observed and expected refer to the same cert pin.
func FingerprintMatch(observed, expected string) bool {
	expected = NormalizeFingerprint(expected)
	if expected == "" {
		return true
	}
	return NormalizeFingerprint(observed) == expected
}