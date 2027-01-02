# Task, execution, and event (v0.3 model)

Phase 2 separates three concepts that were previously folded into console lines and a single task status.

## Definitions

| Concept | Meaning | Storage today |
|---------|---------|----------------|
| **Task** | Operator request: one command line bound to a `TaskID` | `TS_TaskHistory` row (`queued` → terminal) |
| **Execution** | Agent-side work for that `TaskID` (job on wire, BOF run, shell) | `JobWire` while pending; status `sent` / `processing` |
| **Event** | Telemetry line on the console (info/progress) | Appended to `Output`; may or may not change status |

## Status rules (`StatusFromOutput`)

- **Task ack** (`Info` containing `tasked `): no status change.
- **Execution start** (`Info` containing `started `): `processing`.
- **Progress / telemetry** (other `Info`): append output only.
- **Result** (`Good` / `Error`): `completed` / `error`.

Terminal tasks ignore further output ([`task-durability.md`](../operations/task-durability.md)).

## Wire to operators

`TaskHistory` events carry `Timestamp` (created), `SentAt`, `CompletedAt` (all teamserver UTC), plus `CreatedAt` alias on broadcast. Agent-reported times are not trusted for task SLA; session `LastCallIn` remains agent metadata.

## Future work

- Separate `TS_TaskEvent` append-only lines (Phase 3 timeline).
- Explicit execution IDs for fork-and-run jobs sharing one operator task.