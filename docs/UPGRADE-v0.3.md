# Upgrading to Mugen v0.3 (The Girl Downstairs)

Branch line: `develop/v0.3/the-girl-downstairs`.

## Teamserver database

- Schema is versioned in `TS_Meta.schema_version` (see [`docs/operations/db-migrate.md`](operations/db-migrate.md)).
- First start on an old `mugen.db` creates a `.pre-migrate-*.bak` copy automatically.
- **Notes and tags** now live in `TS_Agents` on the teamserver (not only in the operator client SQLite). After upgrade, re-open sessions in the client; metadata syncs from teamserver on agent events.

## Tengu (Linux) and ChaCha20

- Session **ChaCha20 keys** are stored in `TS_Agents.ChaCha20Key`. Without this column (pre-migration DBs), agents could check in after a teamserver restart but **jobs would not decrypt**.
- After upgrading teamserver, existing Tengu sessions should **callback once** (or restart the implant) so keys repopulate if needed.
- C2 crypto is still stream-only (no AEAD); see [`docs/security/c2-crypto-audit.md`](security/c2-crypto-audit.md) and Phase 1b roadmap.

## Operator client

- Mugen Qt client **0.3.0** sends `ClientVersion` on WebSocket login. Profiles may set `Teamserver { MinClientVersion = "0.3.0" }` to reject older or custom clients.
- Optional **TLS pinning**: `Teamserver { PinTeamserverTLS = "AA:BB:..." }` (SHA-256 of operator WebSocket cert, same format as startup log). Client sends `ObservedTeamserverTLS` from the negotiated cert; login succeeds only on match. Success event includes `TeamserverTLS`; Qt client refuses the session if it does not match the certificate it observed on the WebSocket.
- Login hash remains SHA3-256 hex. Profiles may use `PasswordKDF` (Argon2id); legacy plaintext `Password` still works.
- **Reconnect**: logging in again kicks the previous WebSocket session for the same username (no duplicate “already connected” reject).

## Python modules

`MugenFramework/Modules` remain supported in v0.3; no forced migration to Go/Python 3.12-only in this release line.