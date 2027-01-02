# Task durability (v0.3)

Operator-visible task history lives in SQLite (`TS_TaskHistory`). Per-agent **job delivery** uses an in-memory queue on the teamserver process.

## What survives

| Artifact | Storage | Survives operator WS disconnect | Survives teamserver restart |
|----------|---------|----------------------------------|-----------------------------|
| Task row (`queued` → `sent` → `processing` → `completed`/`error`) | SQLite | Yes | Yes |
| Task output chunks | SQLite (`Output` column) | Yes | Yes |
| Pending jobs not yet sent to agent | `Agent.JobQueue` in RAM + `TS_TaskHistory.JobWire` (v0.3 schema v2) | Yes (until restart) | **Yes** if `JobWire` was persisted (`Status=queued`) |
| Agent session crypto / callbacks | RAM + DB metadata | Partial (see agent tables) | Partial |

Status transitions are monotonic in the DB layer (`TaskAdvanceStatus` in `pkg/db/taskhistory.go`), except **error** always wins over other states.

## Lifecycle (happy path)

1. Operator tasks an agent → `TaskRecord` inserts row with `Status=queued`.
2. Agent checks in (HTTP/DNS/…) and asks for jobs → jobs sent on wire → `TaskMarkSent` sets `sent` + `SentAt`.
3. Console events map to status via `StatusFromOutput` (`processing` on "Started …", `completed`/`error` on Good/Error).
4. Output text is appended with `TaskAppendOutput` when present in the callback map.

## Multi-operator

All operators read the same `TS_TaskHistory` rows. There is no per-operator task partition. Concurrent tasking to the same agent shares one `JobQueue`; roadmap item **concurrent session handling** covers lock review.

## Time fields

All task clocks are **teamserver UTC** (`db.TaskServerTimeUTC`, layout `dd/MM/yyyy HH:mm:ss`):

| Column | When set |
|--------|----------|
| `Timestamp` | `TaskRecord` (operator queued) |
| `SentAt` | First transition to `sent` |
| `CompletedAt` | First transition to `completed` or `error` |

WS broadcasts also expose `CreatedAt` as an alias of `Timestamp`. See [`task-execution-event.md`](../architecture/task-execution-event.md).

## Retention

Task rows survive agent removal; see [`task-retention.md`](task-retention.md).

## Gaps (Phase 1 roadmap)

- Jobs queued **after** schema v2 persist a wire blob on `OnJobQueued` until the task reaches **completed** or **error** (not cleared at `sent`). **restoreQueuedJobs** reloads `queued` and rewinds `sent` rows that still have `JobWire` after restart. Tasks without `JobWire` remain history-only; duplicate delivery is possible if the agent already executed the job before crash.
- No explicit idempotency key on agent command delivery (duplicate callbacks depend on agent/command handling).
- `sent` without agent ACK does not automatically re-queue.

See integration tests: `task_lifecycle_test.go`, `demon_http_roundtrip_test.go`, `pkg/db/taskhistory_test.go`.