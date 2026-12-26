package handlers

import (
	"strings"
)

// AgentRequestHeaders returns listener headers with an optional Host: override for
// domain fronting (CDN hostname while connecting to the real C2 in Hosts).
func AgentRequestHeaders(headers []string, hostHeader string) []string {
	out := append([]string(nil), headers...)
	hostHeader = strings.TrimSpace(hostHeader)
	if hostHeader == "" {
		return out
	}
	for _, h := range out {
		i := strings.IndexByte(h, ':')
		if i <= 0 {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(h[:i]), "host") {
			return out
		}
	}
	return append(out, "Host: "+hostHeader)
}