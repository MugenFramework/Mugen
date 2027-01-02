# External agent SDK (MVP)

Goal: let third-party implants (future **Talon** / **Karasu**-style agents) register with Mugen without forking the Qt client magic table, using documented wire semantics rather than a shipped binary SDK.

## Minimum contract (v1)

1. **Register with teamserver** using the service-agent or custom handler path already used for `MagicValue` not equal to Demon/Tengu.
2. **Emit session metadata** the teamserver can map into `agent.Agent` (hostname, user, listener, sleep, etc.).
3. On operator connect, teamserver broadcasts `NewSession` with:
   - `MagicValue` (hex)
   - `AgentKind` = `external` unless overridden
   - `Capabilities` comma list (at least `console` if the operator can task it)
   - `ProtocolVersion` = `1` when using the capability block

See [`agent-capabilities.md`](agent-capabilities.md) for tokens and client gating.

## Reference skeleton (not in-tree)

A minimal external agent should implement:

```
[ transport: HTTP(S) or custom listener hook ]
    -> decrypt/register (profile keys)
    -> periodic check-in
    -> receive jobs (CommandID + buffer)
    -> post output (MUGEN_CONSOLE_MESSAGE-style JSON to teamserver)
```

Mirror existing handlers:

- **Tengu**: `pkg/agent/tengu.go` (HTTP, AEAD v2, INIT PSK)
- **Demon**: `pkg/agent/demons.go` (job queue, pivot, tokens)

For a green-field Linux agent, start from **Tengu** message shapes but assign a new `MagicValue` and register a teamserver dispatch branch (or service agent) that fills `Agent.Info`.

## Client expectations

- Menus default to **console + exit** for unknown magic; explicit `Capabilities` unlocks explorers/networking when the agent actually supports them.
- If `ProtocolVersion` is newer than the client build, the UI logs a warning and keeps magic fallback.

## Testing

- `go test ./pkg/agent -run Capabilities`
- Manual: register a stub service agent; confirm session row and capability-driven menus.

## Roadmap follow-ups

- Published **protobuf/JSON schema** for service agents (optional)
- Example repository `MugenFramework/agent-skeleton` (future)
- Talon/Karasu names are placeholders for operator-facing external implants