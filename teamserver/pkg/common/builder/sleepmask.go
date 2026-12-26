package builder

import (
	"fmt"
	"strings"
)

// SleepMaskTechniqueIDs match payloads/Demon/include/core/SleepObf.h
const (
	sleepMaskNone    = SLEEPOBF_NO_OBF
	sleepMaskEkko    = SLEEPOBF_EKKO
	sleepMaskZilean  = SLEEPOBF_ZILEAN
	sleepMaskFoliage = SLEEPOBF_FOLIAGE
)

// ParseSleepMaskTechnique maps Beacon Builder / profile names to Demon implant ids.
// Aliases: Cronos → Ekko (same timer/APC chain family).
func ParseSleepMaskTechnique(name string) (int, error) {
	switch strings.TrimSpace(strings.ToLower(name)) {
	case "", "waitforsingleobjectex", "none", "plain":
		return sleepMaskNone, nil
	case "foliage":
		return sleepMaskFoliage, nil
	case "ekko", "cronos":
		return sleepMaskEkko, nil
	case "zilean":
		return sleepMaskZilean, nil
	default:
		return sleepMaskNone, fmt.Errorf("unknown sleep mask technique: %q (see payloads/SleepMaskKit/README.md)", name)
	}
}

// ParseSleepMaskJmpGadget maps UI jmp gadget strings to SLEEPOBF_BYPASS_*.
func ParseSleepMaskJmpGadget(name string) int {
	switch strings.TrimSpace(strings.ToLower(name)) {
	case "jmp rax":
		return SLEEPOBF_BYPASS_JMPRAX
	case "jmp rbx":
		return SLEEPOBF_BYPASS_JMPRBX
	default:
		return SLEEPOBF_BYPASS_NONE
	}
}

// SleepMaskTechniqueNames lists techniques shown in Beacon Builder (Sleep Mask Kit).
func SleepMaskTechniqueNames() []string {
	return []string{
		"WaitForSingleObjectEx",
		"Foliage",
		"Ekko",
		"Cronos",
		"Zilean",
	}
}