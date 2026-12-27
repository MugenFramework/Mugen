package builder

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// demonAeadV2FromConfig reports whether the Demon build should enable AEAD v2.
func demonAeadV2FromConfig(cfg map[string]interface{}) bool {
	if v, ok := cfg["DemonAeadV2"].(bool); ok && v {
		return true
	}
	if val, ok := cfg["DemonAeadV2"].(string); ok {
		switch strings.ToLower(strings.TrimSpace(val)) {
		case "1", "true", "yes", "on":
			return true
		}
	}
	return false
}

// demonExtraDefines returns extra -D flags for the Demon agent (exported for tests).
func demonExtraDefines(cfg map[string]interface{}) []string {
	var out []string
	if demonAeadV2FromConfig(cfg) {
		out = append(out, "DEMON_AEAD_V2=1")
	}
	if psk := demonInitPSKDefines(cfg); len(psk) > 0 {
		out = append(out, psk...)
	}
	return out
}

func demonInitPSKFromConfig(cfg map[string]interface{}) string {
	for _, k := range []string{"DemonInitPSK", "TenguInitPSK"} {
		if v, ok := cfg[k].(string); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func demonInitPSKDefines(cfg map[string]interface{}) []string {
	hexKey := demonInitPSKFromConfig(cfg)
	if hexKey == "" {
		return nil
	}
	b, err := hex.DecodeString(hexKey)
	if err != nil || len(b) != 32 {
		return nil
	}
	parts := make([]string, 32)
	for i, x := range b {
		parts[i] = fmt.Sprintf("0x%02x", x)
	}
	return []string{
		"DEMON_INIT_PSK=1",
		"DEMON_INIT_PSK_BYTES={" + strings.Join(parts, ",") + "}",
	}
}