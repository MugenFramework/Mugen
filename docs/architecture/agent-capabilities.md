# Agent capabilities (wire format v1)

Phase 2 introduces a stable capability contract between the teamserver and the Qt client. The client uses capabilities to gate session UI (explorers, networking, exit menus) instead of hard-coding Demon/Tengu magic values.

## Fields on new session packages

Sent in `Session` / `NewSession` body `Info` (see `teamserver/pkg/events/demons.go`):

| Field | Example | Meaning |
|-------|---------|---------|
| `AgentKind` | `tengu`, `demon`, `external` | UX label for notifications and explorer layout |
| `Capabilities` | `console,process_list,file_browser,networking,bof` | Comma-separated capability tokens |
| `ProtocolVersion` | `1` | Wire semantics version for this block |

`MagicValue` remains for backward compatibility and agent protocol dispatch.

## Capability tokens

Defined in `teamserver/pkg/agent/capabilities.go` and mirrored in `client/include/Util/AgentCapabilities.hpp`:

| Token | Typical use |
|-------|-------------|
| `console` | Interact tab, basic exit |
| `process_list` | Process list UI |
| `file_browser` | File explorer UI |
| `networking` | SOCKS / port forward menus |
| `bof` | BOF-related features (future gating) |
| `exit_thread_process` | Demon-style thread/process exit submenu |

## Derivation (v1)

Today capabilities are derived from registered agent `MagicValue`:

- **Tengu**: console, process_list, file_browser, networking, bof
- **Demon**: above + `exit_thread_process`
- **Other**: `console` only

Future agents can override by sending explicit `Capabilities` on registration without changing the client magic constants.

## Client behavior

1. `Packager::DispatchSession` parses wire fields and calls `Util::ApplySessionCapabilities`.
2. If `Capabilities` is missing or empty, the client infers from `MagicValue` (legacy teamservers).
3. Session table and graph context menus use `Util::SessionHasCapability` and `Util::ContextMenuMatchesAgent`.

## Protocol version compatibility

- Teamserver always emits `ProtocolVersion` on `NewSession` (`teamserver/pkg/agent/capabilities.go`, currently `"1"`).
- **Empty wire** (legacy): client infers capabilities from `MagicValue` only.
- **Matching or lower numbered version**: supported; menus use wire capabilities when present.
- **Higher numbered version**: client logs a warning (`CheckSessionProtocolVersion`); operator should upgrade the Qt client.
- **Non-numeric garbage**: warning only; magic fallback still applies.

Go classification: `SessionProtocolCompatClass` in `teamserver/pkg/agent/protocol_version.go`.

## Tests

- Go: `go test ./pkg/agent -run 'Capabilities|SessionProtocol'`
- Manual: connect with a current teamserver; new check-ins should include the three fields; menus unchanged for Tengu/Demon.