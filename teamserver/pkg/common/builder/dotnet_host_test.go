package builder

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDotnetHostDLLPresent(t *testing.T) {
	payloads := findPayloadsDir()
	p := filepath.Join(payloads, "DotnetHost", "DotnetHost.x64.dll")
	st, err := os.Stat(p)
	if err != nil {
		t.Skip("DotnetHost.x64.dll absent; build with: cd payloads/DotnetHost && make CC=x86_64-w64-mingw32-gcc")
	}
	if st.Size() < 1024 {
		t.Fatalf("DotnetHost.x64.dll too small (%d bytes)", st.Size())
	}
}