package db

import (
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// SchemaVersionCurrent is bumped when migrations change on-disk layout.
const SchemaVersionCurrent = 3

const schemaMetaKey = "schema_version"

func (db *DB) ensureMetaTable() {
	_, _ = db.db.Exec(`CREATE TABLE IF NOT EXISTS "TS_Meta" ("Key" text PRIMARY KEY, "Value" text NOT NULL)`)
}

func (db *DB) schemaVersion() int {
	db.ensureMetaTable()
	var raw sql.NullString
	err := db.db.QueryRow(`SELECT Value FROM TS_Meta WHERE Key = ?`, schemaMetaKey).Scan(&raw)
	if err != nil || !raw.Valid {
		return 0
	}
	v, err := strconv.Atoi(raw.String)
	if err != nil {
		return 0
	}
	return v
}

func (db *DB) setSchemaVersion(v int) error {
	db.ensureMetaTable()
	_, err := db.db.Exec(
		`INSERT INTO TS_Meta (Key, Value) VALUES (?, ?)
		 ON CONFLICT(Key) DO UPDATE SET Value = excluded.Value`,
		schemaMetaKey, strconv.Itoa(v),
	)
	return err
}

// SchemaVersion returns the persisted schema version (0 if unversioned legacy).
func (db *DB) SchemaVersion() int {
	return db.schemaVersion()
}

func (db *DB) runMigrations() error {
	v := db.schemaVersion()
	if v >= SchemaVersionCurrent {
		return nil
	}
	if err := db.backupBeforeMigrate(); err != nil {
		return fmt.Errorf("pre-migrate backup: %w", err)
	}
	if v < 1 {
		db.migrateToV1()
		if err := db.setSchemaVersion(1); err != nil {
			return err
		}
		v = 1
	}
	if v < 2 {
		db.migrateToV2()
		if err := db.setSchemaVersion(2); err != nil {
			return err
		}
		v = 2
	}
	if v < 3 {
		db.migrateToV3()
		if err := db.setSchemaVersion(3); err != nil {
			return err
		}
		v = 3
	}
	if v < SchemaVersionCurrent {
		return fmt.Errorf("schema version %d < current %d but no migration defined", v, SchemaVersionCurrent)
	}
	return nil
}

func (db *DB) backupBeforeMigrate() error {
	if db.path == "" {
		return nil
	}
	src, err := os.Open(db.path)
	if err != nil {
		return err
	}
	defer src.Close()

	name := filepath.Base(db.path)
	dir := filepath.Dir(db.path)
	stamp := time.Now().UTC().Format("20060102T150405Z")
	dstPath := filepath.Join(dir, name+".pre-migrate-"+stamp+".bak")

	dst, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return err
	}
	return nil
}

// migrateToV1 rolls forward legacy teamserver DBs to the v0.3 baseline.
func (db *DB) migrateToV1() {
	db.db.Exec(`ALTER TABLE TS_Agents ADD COLUMN "MagicValue" int DEFAULT 0`)
	db.db.Exec(`ALTER TABLE TS_Agents ADD COLUMN "Alias" text DEFAULT ''`)
	db.db.Exec(`ALTER TABLE TS_Agents ADD COLUMN "Tags" text DEFAULT ''`)
	db.db.Exec(`ALTER TABLE TS_Agents ADD COLUMN "Notes" text DEFAULT ''`)
	db.db.Exec(`ALTER TABLE TS_Agents ADD COLUMN "Color" text DEFAULT ''`)
	db.db.Exec(`ALTER TABLE TS_Agents ADD COLUMN "Hidden" int DEFAULT 0`)
	db.db.Exec(`ALTER TABLE TS_Agents ADD COLUMN "ChaCha20Key" text DEFAULT ''`)
	db.db.Exec(`CREATE TABLE IF NOT EXISTS "TS_Tunnels" ("AgentID" text, "Type" text, "BindPort" int, "RemoteHost" text, "RemotePort" int)`)
	db.db.Exec(`CREATE TABLE IF NOT EXISTS "TS_Resources" ("Name" text UNIQUE, "Path" text, "Kind" text, "Size" int, "AddedAt" text, "User" text, "Hash" text)`)
	db.db.Exec(`ALTER TABLE TS_Resources ADD COLUMN "User" text DEFAULT ''`)
	db.db.Exec(`ALTER TABLE TS_Resources ADD COLUMN "Hash" text DEFAULT ''`)
	db.db.Exec(`CREATE TABLE IF NOT EXISTS "TS_TaskHistory" ("TaskID" text UNIQUE, "AgentID" text, "AgentType" text, "Operator" text, "CommandLine" text, "Output" text DEFAULT '', "Comment" text DEFAULT '', "Timestamp" text, "Status" text DEFAULT 'queued', "SentAt" text DEFAULT '', "CompletedAt" text DEFAULT '')`)
	db.db.Exec(`ALTER TABLE TS_TaskHistory ADD COLUMN "Status" text DEFAULT 'completed'`)
	db.db.Exec(`ALTER TABLE TS_TaskHistory ADD COLUMN "SentAt" text DEFAULT ''`)
	db.db.Exec(`ALTER TABLE TS_TaskHistory ADD COLUMN "CompletedAt" text DEFAULT ''`)
}

func (db *DB) migrateToV2() {
	db.db.Exec(`ALTER TABLE TS_TaskHistory ADD COLUMN "JobWire" text DEFAULT ''`)
}

func (db *DB) migrateToV3() {
	db.db.Exec(`CREATE TABLE IF NOT EXISTS "TS_OperatorEvent" (
		"EventID" INTEGER PRIMARY KEY AUTOINCREMENT,
		"AtUTC" text NOT NULL,
		"Operator" text DEFAULT '',
		"Kind" text NOT NULL,
		"AgentID" text DEFAULT '',
		"Detail" text DEFAULT ''
	)`)
	db.db.Exec(`CREATE INDEX IF NOT EXISTS idx_operator_event_agent ON TS_OperatorEvent(AgentID)`)
}