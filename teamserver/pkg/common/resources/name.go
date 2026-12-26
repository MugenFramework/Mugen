package resources

import (
	"path/filepath"
	"strings"
)

// SafeFileName returns a basename suitable for storage under data/resources/.
// Rejects path separators and traversal (..).
func SafeFileName(name string) (string, bool) {
	if name == "" {
		return "", false
	}
	if strings.Contains(name, "/") || strings.Contains(name, `\`) {
		return "", false
	}
	base := filepath.Base(name)
	if base == "" || base == "." || base == ".." || base != name {
		return "", false
	}
	return base, true
}