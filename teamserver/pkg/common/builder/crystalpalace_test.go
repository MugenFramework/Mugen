package builder

import "testing"

func TestCrystalPalacePreset(t *testing.T) {
	cfg := map[string]any{
		"CrystalPalace":    true,
		"Indirect Syscall": true,
		"Stack Duplication": true,
	}
	ApplyCrystalPalaceBuilderPreset(cfg)
	if cfg["Indirect Syscall"].(bool) {
		t.Fatal("expected indirect syscall forced off")
	}
	if cfg["Stack Duplication"].(bool) {
		t.Fatal("expected stack duplication forced off")
	}
}

func TestCrystalPalaceDisabled(t *testing.T) {
	cfg := map[string]any{"Indirect Syscall": true}
	ApplyCrystalPalaceBuilderPreset(cfg)
	if !cfg["Indirect Syscall"].(bool) {
		t.Fatal("preset should not run without CrystalPalace flag")
	}
}