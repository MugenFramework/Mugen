package agent

import (
	"strings"
	"testing"
)

func TestCapabilitiesFor_tenguAndDemon(t *testing.T) {
	tengu := &Agent{Info: &AgentInfo{MagicValue: TENGU_MAGIC_VALUE}}
	demon := &Agent{Info: &AgentInfo{MagicValue: DEMON_MAGIC_VALUE}}

	tCaps := CapabilitiesFor(tengu)
	if len(tCaps) < 5 {
		t.Fatalf("tengu caps: %v", tCaps)
	}
	if !containsCap(tCaps, CapNetworking) || containsCap(tCaps, CapExitThreadProcess) {
		t.Fatalf("tengu caps unexpected: %v", tCaps)
	}

	dCaps := CapabilitiesFor(demon)
	if !containsCap(dCaps, CapExitThreadProcess) {
		t.Fatalf("demon missing exit_thread_process: %v", dCaps)
	}
}

func TestCapabilitiesWire_commaSeparated(t *testing.T) {
	a := &Agent{Info: &AgentInfo{MagicValue: TENGU_MAGIC_VALUE}}
	w := CapabilitiesWire(a)
	for _, want := range []string{CapConsole, CapFileBrowser} {
		if !strings.Contains(w, want) {
			t.Fatalf("wire %q missing %q", w, want)
		}
	}
}

func TestAgentKind(t *testing.T) {
	if AgentKind(&Agent{Info: &AgentInfo{MagicValue: TENGU_MAGIC_VALUE}}) != "tengu" {
		t.Fatal("kind tengu")
	}
	if AgentKind(&Agent{Info: &AgentInfo{MagicValue: DEMON_MAGIC_VALUE}}) != "demon" {
		t.Fatal("kind demon")
	}
}

func containsCap(caps []string, want string) bool {
	for _, c := range caps {
		if c == want {
			return true
		}
	}
	return false
}