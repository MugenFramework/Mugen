package builder

import "testing"

func TestDemonExtraDefines_AEAD(t *testing.T) {
	tests := map[string]bool{
		"true":  true,
		"TRUE":  true,
		"1":     true,
		"yes":   true,
		"on":    true,
		"false": false,
		"":      false,
	}
	for in, want := range tests {
		got := demonAeadV2FromConfig(map[string]interface{}{"DemonAeadV2": in})
		if got != want {
			t.Errorf("DemonAeadV2=%q: got %v want %v", in, got, want)
		}
	}
	defs := demonExtraDefines(map[string]interface{}{"DemonAeadV2": "true"})
	if len(defs) != 1 || defs[0] != "DEMON_AEAD_V2=1" {
		t.Fatalf("defines: %v", defs)
	}
	if got := demonExtraDefines(map[string]interface{}{}); len(got) != 0 {
		t.Fatalf("expected no defines, got %v", got)
	}
	if !demonAeadV2FromConfig(map[string]interface{}{"DemonAeadV2": true}) {
		t.Fatal("bool true")
	}
}