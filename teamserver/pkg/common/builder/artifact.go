package builder

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"Mugen/pkg/utils"
)

const artifactKitDir = "ArtifactKit"

// LoadArtifactShellcodeStub returns the reflective-loader stub prepended to the Demon DLL for shellcode builds.
// template: default (Kayn loader), kayn (alias), or a bare filename under payloads/ArtifactKit/ (e.g. custom.x64.bin).
func LoadArtifactShellcodeStub(arch int, template string) ([]byte, error) {
	name := strings.TrimSpace(strings.ToLower(template))
	switch name {
	case "", "default", "kayn":
		name = "default"
	case "mugen", "mugen-inject":
		name = "mugen-inject"
	}

	var suffix string
	if arch == ARCHITECTURE_X64 {
		suffix = "x64"
	} else {
		suffix = "x86"
	}

	payloads := findPayloadsDir()
	candidates := []string{
		filepath.Join(payloads, artifactKitDir, fmt.Sprintf("%s.%s.bin", name, suffix)),
		filepath.Join(payloads, artifactKitDir, name+".bin"),
	}
	if name == "default" {
		candidates = append(candidates, filepath.Join(payloads, fmt.Sprintf("Shellcode.%s.bin", suffix)))
	}
	if name == "mugen-inject" {
		candidates = append(candidates, filepath.Join(payloads, fmt.Sprintf("DllLdr.%s.bin", suffix)))
	}

	for _, path := range candidates {
		data, err := os.ReadFile(path)
		if err == nil && len(data) > 0 {
			return data, nil
		}
	}
	return nil, fmt.Errorf("artifact stub not found for template %q (arch %s); place stubs under payloads/%s/", template, suffix, artifactKitDir)
}

// ArtifactTemplateNames lists built-in loader template ids for the Beacon Builder UI.
func ArtifactTemplateNames() []string {
	return []string{"default", "kayn", "mugen-inject"}
}

func findPayloadsDir() string {
	root := utils.GetTeamserverPath()
	for i := 0; i < 6; i++ {
		p := filepath.Join(root, "payloads")
		if _, err := os.Stat(filepath.Join(p, artifactKitDir)); err == nil {
			return p
		}
		if _, err := os.Stat(filepath.Join(p, "Shellcode.x64.bin")); err == nil {
			return p
		}
		parent := filepath.Dir(root)
		if parent == root {
			break
		}
		root = parent
	}
	return filepath.Join(utils.GetTeamserverPath(), "payloads")
}