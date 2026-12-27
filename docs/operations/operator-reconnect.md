# Operator WebSocket reconnect (v0.3)

## Behaviour

When an operator authenticates successfully, the teamserver calls `disconnectOtherOperatorSessions(username, newClientID)`:

- Any **other** authenticated client with the same username is closed and removed from `Clients`.
- The new session receives `SendAllPackagesToNewClient` (event replay + agents + resources) once.

This replaces the old logic that compared the **new** client’s empty `Username` to the login user (which never blocked duplicates) and then rejected the new login with `UserAlreadyExits`.

## Side effects

| Action | On reconnect |
|--------|----------------|
| Chat “user connected” | One `NewUserConnected` for the new session |
| Stale session | `UserDisconnected` for kicked session |
| Tasking / agents | No duplicate task creation from reconnect alone; state is read from teamserver DB + in-memory agents |
| Event replay | Full `EventsList` replay to new socket (can be large; expected for sync) |

## Tests

`operator_sessions_test.go`