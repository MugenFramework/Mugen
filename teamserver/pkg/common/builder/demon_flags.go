package builder

import "strings"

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
	if demonAeadV2FromConfig(cfg) {
		return []string{"DEMON_AEAD_V2=1"}
	}
	return nil
}