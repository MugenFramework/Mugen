package agent

import (
	"strconv"
	"strings"
)

// SessionProtocolCompat describes how a NewSession ProtocolVersion wire value
// compares to this teamserver build (agent-capabilities.md).
type SessionProtocolCompat int

const (
	SessionProtocolLegacy SessionProtocolCompat = iota
	SessionProtocolSupported
	SessionProtocolNewerThanServer
	SessionProtocolInvalid
)

// SessionProtocolCompatClass classifies the wire ProtocolVersion from a session package.
// Empty means a legacy teamserver or agent that predates the field.
func SessionProtocolCompatClass(wire string) SessionProtocolCompat {
	wire = strings.TrimSpace(wire)
	if wire == "" {
		return SessionProtocolLegacy
	}
	if wire == ProtocolVersion {
		return SessionProtocolSupported
	}
	agentVer, errA := strconv.Atoi(wire)
	serverVer, errS := strconv.Atoi(ProtocolVersion)
	if errA != nil || errS != nil {
		return SessionProtocolInvalid
	}
	switch {
	case agentVer == serverVer:
		return SessionProtocolSupported
	case agentVer > serverVer:
		return SessionProtocolNewerThanServer
	default:
		// Older numbered versions remain readable with magic fallback.
		return SessionProtocolSupported
	}
}