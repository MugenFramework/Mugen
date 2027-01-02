# Workspace / engagement (design, Phase 3)

Not implemented in v0.3.1; this note scopes a future **engagement** object above raw sessions.

## Goal

Let several operators share one labeled scope (exercise, customer lab, purple-team run) with:

- Included session IDs (and hidden callbacks policy)
- Shared notes / tags (today: per-agent on teamserver)
- Linked resources (subset of `TS_Resources`)
- Operator roster + timeline filter default

## Non-goals (v0.4+)

- Replacing `TS_Agents` as the live index
- Per-engagement teamserver process (single SQLite DB stays)

## Suggested model

| Field | Purpose |
|-------|---------|
| `EngagementID` | UUID slug |
| `Name` | Human label |
| `Operators` | Allow-list or open |
| `AgentIDs` | Explicit membership; empty = all |
| `Notes` | Markdown scope brief |

Client: sidebar picks engagement → session table + Ops timeline filtered.

## Dependencies

- Operator timeline (`TS_OperatorEvent`) — shipped v0.3.1
- Task attribution — shipped v0.2+