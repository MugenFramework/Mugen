package utils

import (
	"strconv"
	"strings"
)

// VersionAtLeast reports whether clientVer is >= minVer (numeric major.minor.patch only).
// Pre-release suffixes (-dev, -rc1, …) are stripped before comparison.
// Empty minVer accepts any client. Non-empty minVer rejects empty or malformed clientVer.
func VersionAtLeast(clientVer, minVer string) bool {
	minVer = strings.TrimSpace(minVer)
	if minVer == "" {
		return true
	}
	c := parseVersionTriple(clientVer)
	m := parseVersionTriple(minVer)
	if c == nil || m == nil {
		return false
	}
	for i := 0; i < 3; i++ {
		if c[i] > m[i] {
			return true
		}
		if c[i] < m[i] {
			return false
		}
	}
	return true
}

func parseVersionTriple(s string) []int {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	if i := strings.IndexAny(s, "-+"); i >= 0 {
		s = s[:i]
	}
	parts := strings.Split(s, ".")
	if len(parts) < 1 || len(parts) > 3 {
		return nil
	}
	out := make([]int, 3)
	for i := 0; i < len(parts); i++ {
		n, err := strconv.Atoi(strings.TrimSpace(parts[i]))
		if err != nil || n < 0 {
			return nil
		}
		out[i] = n
	}
	return out
}