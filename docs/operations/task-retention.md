# Task history retention

## Policy (v0.3)

- **`TS_TaskHistory` rows are not deleted** when an agent session ends (`Died`), is hidden, or when `AgentRemove` clears `TS_Agents`.
- Operators may delete individual rows from the client (explicit `TaskDelete`).
- Loot files under `data/loot/` follow separate retention ([loot persistence](../operations/task-durability.md)).

## Why

Investigations need command history after callbacks go dead. Task rows reference `AgentID` as a stable string (`deadbeef` / `TU-…`); the session table is a live view, not the archival key.

## Implementation notes

- `pkg/db/taskhistory.go` — no foreign key cascade to agents.
- `TaskFailOpenForAgent` marks open tasks `error` with a note when the operator marks the agent dead; rows remain.
- Test: `TestTaskHistory_retainedWhenAgentRowRemoved` in `taskhistory_test.go`.

## Gaps

- No automatic purge by age (operator / future profile knob).
- Orphaned `AgentID` in history after DB wipe of agents only — acceptable; alias may be empty in UI.