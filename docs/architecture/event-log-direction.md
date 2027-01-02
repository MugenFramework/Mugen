# Event log direction (design note)

Roadmap Phase 2: choose how **mutable session state** and **append-only operations** coexist without another Havoc-sized rewrite.

## Current state

| Stream | Mutable? | Examples |
|--------|----------|----------|
| Session view | Yes | check-in times, sleep, tags, hidden, alias |
| Task history | Append output; status monotonic | `TS_TaskHistory` |
| Packager firehose | Ephemeral over WS | `DemonOutput`, listener events, chat |

Full reconnect replays session + task lists from DB plus live events.

## Recommended direction (incremental)

1. **Keep** `TS_Agents` as the fast session index; continue broadcasting deltas on change.
2. **Treat** `TS_TaskHistory` as the task audit log (already durable).
3. **Add later** `TS_OperatorEvent` (append-only): login, listener start, task create, mark-dead — one JSON blob per row, indexed by time and `AgentID`.
4. **Do not** mirror every console line into the event log; task output stays in `TS_TaskHistory.Output` until timeline UI needs finer slices.

## Client impact

Phase 3 **global timeline** reads operator events + task rows + session milestones. No packager rename in v0.3.x.

## Migration

Schema bump via `TS_Meta.schema_version`; new table empty on upgrade; backfill optional from `TS_TaskHistory` timestamps only (no invented events).