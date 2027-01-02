# Havoc inheritance map (design note)

Phase 2 roadmap item: document what remains upstream-shaped so refactors stay incremental until Core stability (Phase 1) stays green.

## Still Havoc-shaped (intentional in v0.3)

| Area | Location | Notes |
|------|----------|--------|
| Job / CommandID wire | `pkg/agent/agent.go`, Demon/Tengu sources | Command IDs and buffers match GPL Havoc lineage |
| Packager events | `pkg/packager`, `pkg/events/demons.go` | Event names (`Session`, `Demon`, …) kept for client compatibility |
| Profile YAOTL | `pkg/profile/yaotl` | Fork of HCL/YAOTL stack from Havoc profiles |
| Qt client shell | `client/src/Mugen/*`, `TeamserverTab*` | Layout and dispatch mirror Havoc; Mugen themes/branding layered |
| Demon reflective loader | `payloads/Demon`, `ReflectiveLoaderKit` | Replaced stubs in v0.2 but same loading contract |
| DB table names | `TS_Agents`, `TS_TaskHistory`, … | Schema extended, not renamed |

## Mugen-owned replacements (v0.1–v0.3)

| Area | Notes |
|------|--------|
| Branding / themes | Mugen + Havoc Classic |
| Tengu agent | New Linux implant, BOF loader, modules under `Modules/tengu/` |
| Task durability | `TS_TaskHistory` status machine, `JobWire` replay |
| Operator WS KEX | `OperatorKEX`, encrypted WS packages |
| AEAD v2 + INIT PSK | Tengu/Demon application crypto hardening |
| Capabilities wire | `AgentKind`, `Capabilities`, `ProtocolVersion` |
| Auth | Argon2id operator passwords, per-IP backoff |

## Refactor boundaries (do not big-bang)

1. **Renaming events** (`Demon` → `Agent`) without client/protocol version bump.
2. **Replacing packager JSON** before external agents ship.
3. **Splitting teamserver** monolith before concurrency tests cover multi-operator tasking.

## When to bump `ProtocolVersion`

Bump `teamserver/pkg/agent.ProtocolVersion` when:

- Capability tokens gain new required semantics
- `NewSession` Info keys change meaning (not just additive optional fields)

Additive optional fields do not require a bump if older clients ignore them.

## References

- Framework ROADMAP Phase 2
- [`agent-capabilities.md`](agent-capabilities.md)
- [`c2-crypto-audit.md`](../security/c2-crypto-audit.md)