package builder

import (
	"os"
	"testing"
)

func TestLoadArtifactShellcodeStubMugenInject(t *testing.T) {
	data, err := LoadArtifactShellcodeStub(ARCHITECTURE_X64, "mugen-inject")
	if err != nil {
		t.Skip("DllLdr.x64.bin not present:", err)
	}
	if len(data) < 100 {
		t.Fatalf("stub too small: %d", len(data))
	}
}

func TestLoadArtifactShellcodeStubDefault(t *testing.T) {
	// Run: cd teamserver && go test ./pkg/common/builder/ -run Artifact
	if wd, _ := os.Getwd(); wd == "" {
		t.Skip("no cwd")
	}

	data, err := LoadArtifactShellcodeStub(ARCHITECTURE_X64, "default")
	if err != nil {
		t.Fatalf("LoadArtifactShellcodeStub: %v", err)
	}
	if len(data) < 100 {
		t.Fatalf("stub too small: %d", len(data))
	}
	if len(data) >= 2 && string(data[:2]) == "MZ" {
		t.Fatalf("stage-0 stub must be raw shellcode, not a PE (got MZ header)")
	}
}

func TestLoadArtifactShellcodeStubMugenInjectNotPE(t *testing.T) {
	data, err := LoadArtifactShellcodeStub(ARCHITECTURE_X64, "mugen-inject")
	if err != nil {
		t.Skip(err)
	}
	if len(data) >= 2 && string(data[:2]) == "MZ" {
		t.Fatalf("inject stub must be raw .text extract, not PE")
	}
}