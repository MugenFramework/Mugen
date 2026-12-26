package builder

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// CrystalPalaceEnabled is true when the operator opts into [Crystal-Havoc](https://github.com/calv004/Crystal-Havoc) workflow.
func CrystalPalaceEnabled(cfg map[string]any) bool {
	if cfg == nil {
		return false
	}
	v, ok := cfg["CrystalPalace"].(bool)
	return ok && v
}

// ApplyCrystalPalaceBuilderPreset turns off Demon syscall/spoof features that Crystal Palace replaces.
func ApplyCrystalPalaceBuilderPreset(cfg map[string]any) {
	if !CrystalPalaceEnabled(cfg) {
		return
	}
	cfg["Indirect Syscall"] = false
	cfg["Stack Duplication"] = false
}

// WriteCrystalPalaceCoreDLL saves the raw Demon DLL for external linking with Crystal-Havoc.
func WriteCrystalPalaceCoreDLL(outputPath string, dllBytes []byte) (corePath string, err error) {
	if outputPath == "" || len(dllBytes) == 0 {
		return "", fmt.Errorf("missing output path or dll bytes")
	}
	ext := filepath.Ext(outputPath)
	corePath = strings.TrimSuffix(outputPath, ext) + ".core.dll"
	if err = os.WriteFile(corePath, dllBytes, 0644); err != nil {
		return "", err
	}
	return corePath, nil
}