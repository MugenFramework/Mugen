package agent

import "testing"

// Mirrors payloads/Demon HashStringA with HASH_KEY 5381 (Win32.h default).
func hashStringA(s string) uint32 {
	h := uint32(5381)
	for i := 0; i < len(s); i++ {
		h = (h<<5 + h) + uint32(s[i])
	}
	return h
}

func TestReflectiveLoaderExportNameHashes(t *testing.T) {
	names := map[string]uint32{
		"ReflectiveLoader": 0xa6caa1c5,
		"KaynLoader":       0xffe885ef,
		"MugenLoader":      0xc208c6f8,
	}
	for name, want := range names {
		if got := hashStringA(name); got != want {
			t.Fatalf("%s hash: got %#x want %#x", name, got, want)
		}
	}
}