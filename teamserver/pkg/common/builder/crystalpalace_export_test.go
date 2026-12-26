package builder

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteCrystalPalaceCoreDLL(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "beacon.bin")
	dll := []byte{0x4d, 0x5a, 0x01, 0x02}
	corePath, err := WriteCrystalPalaceCoreDLL(out, dll)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "beacon.core.dll")
	if corePath != want {
		t.Fatalf("path=%q want %q", corePath, want)
	}
	data, err := os.ReadFile(corePath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != string(dll) {
		t.Fatalf("core bytes mismatch")
	}
}