# Demon C2 framing (maintainer reference)

Stable overview of how the Windows agent talks to the Go teamserver. This is not a full reimplementation spec; it anchors Phase 2 roadmap work and links deeper wire docs.

## Transports

Demon uses the same listener stack as legacy Havoc: **HTTP/HTTPS** (primary), plus **SMB pivot**, **TCP child**, and profile-driven **DNS/DoH** where enabled in the build. The teamserver dispatches on listener type; agent magic `DEMON_MAGIC_VALUE` selects `pkg/agent/demons.go` handlers.

## HTTP check-in envelope

Typical HTTPS transaction:

1. Agent POST/GET to profile URIs with camouflaged headers/body.
2. Body contains a length-prefixed binary package: `Size`, `Magic`, `AgentID` (big-endian fields), then payload bytes.
3. Payload is either **legacy stream crypto** (ChaCha20 with session key from registration) or **AEAD v2** (`0x02` frame) after upgrade. See [`docs/security/demon-aead-v2-wire.md`](../security/demon-aead-v2-wire.md).

Inner plaintext (post-decrypt) follows the Havoc job model: **CommandID**, **RequestID**, argument buffer, repeated per frame.

## Session lifecycle

| Phase | Crypto | Notes |
|-------|--------|--------|
| Registration / INIT | Legacy stream + optional INIT PSK body | Establishes agent ID and session keys |
| Steady state jobs | Stream or AEAD v2 | `GET_JOB` / output loops |
| Operator tasks | Teamserver queues `Job` rows with `TaskID` | See [`task-durability.md`](../operations/task-durability.md) |

Registration metadata (hostname, user, listener, sleep) is stored in `TS_Agents` and broadcast to operators as `NewSession` with capability fields ([`agent-capabilities.md`](agent-capabilities.md)).

## INIT PSK and metadata

v0.3 adds optional **INIT PSK** sealing for registration bodies (shared with Tengu). When the profile PSK is set, cleartext INIT is rejected. Wire details: teamserver `pkg/handlers` and `docs/security/c2-crypto-audit.md`.

## What changes in v0.3+

- Application **AEAD v2** optional on Demon (`DemonAeadV2` build flag).
- **ProtocolVersion** + **Capabilities** on session events (not on the implant binary header).
- No macOS agent; no protocol rewrite in v0.3.0.

## Related code

- Teamserver: `pkg/agent/demons.go`, `pkg/handlers/*`
- Implant: `payloads/Demon/src/`, `payloads/Demon/docs/`
- Tests: `pkg/handlers/demon_http_roundtrip_test.go`, `pkg/agent/demon_aead_v2_test.go`