# Teamserver SQLite schema versioning (v0.3)

The teamserver stores state in `data/mugen.db` (path configurable). Schema evolution is tracked in table **`TS_Meta`**, key **`schema_version`**.

## Current version

Code constant: `db.SchemaVersionCurrent` (see `teamserver/pkg/db/schema.go`). New databases are created at that version. Existing databases without `TS_Meta` are treated as **version 0** and stepped forward.

## Automatic migrate

On `DatabaseNew` when the file already exists:

1. Read `schema_version` (0 if missing).
2. If version &lt; current: copy the DB file to  
   `<name>.pre-migrate-<UTC-timestamp>.bak` in the same directory (mode `0600`).
3. Run numbered migrations (`migrateToV1`, `migrateToV2`, …) and update `schema_version`.

**v2:** `TS_TaskHistory.JobWire` — serialized operator job for queue replay after restart.

**v3:** `TS_OperatorEvent` — append-only operator timeline (login, task create, mark dead).

Re-opening an up-to-date DB does **not** create another backup.

## Manual backup (recommended before upgrades)

```bash
cp -a data/mugen.db "data/mugen.db.manual-$(date -u +%Y%m%dT%H%M%SZ).bak"
```

Stop the teamserver before copying if you need a crash-consistent snapshot; the automatic pre-migrate copy runs with the teamserver starting up (SQLite WAL may still be acceptable for mugen’s usage, but manual cold copy is safest).

## Rolling back

Restore from a `.bak` file and restart the teamserver. If you restore an older schema, the next start will re-run migrations and create a **new** pre-migrate backup unless you also restore matching code.

## Adding a migration

1. Increment `SchemaVersionCurrent`.
2. Add `migrateToVN()` and hook it in `runMigrations()`.
3. Add a test under `pkg/db/schema_test.go` or extend an existing migration test.