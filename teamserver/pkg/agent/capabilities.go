package agent

import "strings"

// Wire capability tokens (agent-capabilities.md). Stable across teamserver and client.
const (
	CapConsole           = "console"
	CapProcessList       = "process_list"
	CapFileBrowser       = "file_browser"
	CapNetworking        = "networking"
	CapBOF               = "bof"
	CapExitThreadProcess = "exit_thread_process"
)

// ProtocolVersion is bumped when capability or session wire fields change semantics.
const ProtocolVersion = "1"

// AgentKind is a display/UX label sent to the client (not a security boundary).
func AgentKind(a *Agent) string {
	if a == nil || a.Info == nil {
		return "unknown"
	}
	switch a.Info.MagicValue {
	case TENGU_MAGIC_VALUE:
		return "tengu"
	case DEMON_MAGIC_VALUE:
		return "demon"
	default:
		return "external"
	}
}

// CapabilitiesFor returns feature flags for a registered agent instance.
func CapabilitiesFor(a *Agent) []string {
	if a == nil || a.Info == nil {
		return nil
	}
	switch a.Info.MagicValue {
	case TENGU_MAGIC_VALUE:
		return []string{
			CapConsole, CapProcessList, CapFileBrowser, CapNetworking, CapBOF,
		}
	case DEMON_MAGIC_VALUE:
		return []string{
			CapConsole, CapProcessList, CapFileBrowser, CapNetworking, CapBOF, CapExitThreadProcess,
		}
	default:
		return []string{CapConsole}
	}
}

func CapabilitiesWire(a *Agent) string {
	return strings.Join(CapabilitiesFor(a), ",")
}