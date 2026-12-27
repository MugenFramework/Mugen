# Concurrent operator sessions (v0.3)

Multiple operator clients may connect over WebSocket at the same time. Shared state:

| Resource | Coordination |
|----------|----------------|
| Operator WS clients | `sync.Map` of clients; per-client `Mutex` on send |
| Agent metadata (alias, tags) | Last write wins via DB `AgentUpdate` |
| **`JobQueue`** | `jobQueueMtx` on `agent.Agent` — `AddJobToQueue`, `GetQueuedJobs`, `ClearJobQueue` |
| Task history (`TS_TaskHistory`) | SQLite single-writer; status via `TaskAdvanceStatus` |
| `CurrentTaskID` | `sync.Map` per agent |

## Tasking race

Two operators tasking the same agent append to the same `JobQueue`. The mutex keeps queue slices consistent; delivery order is FIFO per agent callback.

## Not covered yet

- Row-level locking on operator edit of the same task comment
- Idempotent re-deliver of `sent` tasks after teamserver restart (see task durability doc)

Tests: `pkg/agent/jobqueue_test.go` (concurrent append).