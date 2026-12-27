# Dead agent session policy (v0.3)

When an operator marks a callback **Dead** (`Session.MarkAsDead` / `Teamserver.Died`):

1. **`Active`** is set false and persisted in `TS_Agents`.
2. In-memory **`JobQueue`** is cleared (pending wire jobs are dropped).
3. **Task history** rows for that agent in non-terminal states (`queued`, `sent`, `processing`) move to **`error`** with a standard output line: `Agent marked dead; task not completed`.
4. Pivot links are removed (`UnlinkFromAll`); SOCKS listeners on the agent are closed.

Marking **Alive** again sets `Active=true` only. It does **not** restore cleared jobs or failed tasks.

## Agent identifiers

Tasks may be keyed by `NameID` (hex) or `DisplayID` (`DN-…` / `TU-…`). `Died` fails open tasks for both when they differ.

## Operator client

UI session table state (`Dead` mark) should match DB `Active=0`. Pending tasks in history show `error` after mark-dead instead of staying `queued` indefinitely.

## Code

- `cmd/server/agent.go` — `Died`, `failOpenTasksForAgent`
- `pkg/db/taskhistory.go` — `TaskFailOpenForAgent`
- `pkg/agent/agent.go` — `ClearJobQueue`, `jobQueueMtx` on queue mutations