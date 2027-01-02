package db

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	existed bool
	db      *sql.DB
	path    string
}

func DatabaseNew(dbpath string) (*DB, error) {
	var (
		db  = new(DB)
		err error
	)

	db.path = dbpath

	if dir := filepath.Dir(dbpath); dir != "" && dir != "." {
		if err = os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}

	db.existed = true
	if _, err = os.Stat(dbpath); os.IsNotExist(err) {
		db.existed = false
	}

	/* creates and or opens a db */
	db.db, err = sql.Open("sqlite3", db.path)
	if err != nil {
		return nil, err
	}

	if !db.existed {

		/* create db tables */
		err = db.init()
		if err != nil {
			return nil, err
		}

	} else if err = db.runMigrations(); err != nil {
		return nil, err
	}

	return db, nil
}

func (db *DB) init() error {
	var err error

	_, err = db.db.Exec(`CREATE TABLE "TS_Listeners" ("Name" text UNIQUE, "Protocol" text, "Config" text);`)
	if err != nil {
		return err
	}

	_, err = db.db.Exec(`CREATE TABLE "TS_Agents" ("AgentID" int, "Active" int, "Reason" string, "AESKey" string, "AESIv" string, "ChaCha20Key" string, "Hostname" string, "Username" string, "DomainName" string, "ExternalIP" string, "InternalIP" string, "ProcessName" string, BaseAddress int, "ProcessPID" int, "ProcessTID" int, "ProcessPPID" int, "ProcessArch" string, "Elevated" string, "OSVersion" string, "OSArch" string, "SleepDelay" int, "SleepJitter" int, "KillDate" int, "WorkingHours" int, "FirstCallIn" string, "LastCallIn" string, "MagicValue" int DEFAULT 0, "Alias" text DEFAULT '', "Tags" text DEFAULT '', "Notes" text DEFAULT '', "Color" text DEFAULT '', "Hidden" int DEFAULT 0);`)
	if err != nil {
		return err
	}

	_, err = db.db.Exec(`CREATE TABLE "TS_Links" ("ParentAgentID" int, "LinkAgentID" int);`)
	if err != nil {
		return err
	}

	_, err = db.db.Exec(`CREATE TABLE "TS_Tunnels" ("AgentID" text, "Type" text, "BindPort" int, "RemoteHost" text, "RemotePort" int);`)
	if err != nil {
		return err
	}

	_, err = db.db.Exec(`CREATE TABLE "TS_Resources" ("Name" text UNIQUE, "Path" text, "Kind" text, "Size" int, "AddedAt" text, "User" text, "Hash" text);`)
	if err != nil {
		return err
	}

	_, err = db.db.Exec(`CREATE TABLE "TS_TaskHistory" ("TaskID" text UNIQUE, "AgentID" text, "AgentType" text, "Operator" text, "CommandLine" text, "Output" text DEFAULT '', "Comment" text DEFAULT '', "Timestamp" text, "Status" text DEFAULT 'queued', "SentAt" text DEFAULT '', "CompletedAt" text DEFAULT '', "JobWire" text DEFAULT '');`)
	if err != nil {
		return err
	}

	_, err = db.db.Exec(`CREATE TABLE "TS_OperatorEvent" (
		"EventID" INTEGER PRIMARY KEY AUTOINCREMENT,
		"AtUTC" text NOT NULL,
		"Operator" text DEFAULT '',
		"Kind" text NOT NULL,
		"AgentID" text DEFAULT '',
		"Detail" text DEFAULT ''
	);`)
	if err != nil {
		return err
	}
	_, _ = db.db.Exec(`CREATE INDEX idx_operator_event_agent ON TS_OperatorEvent(AgentID)`)

	db.ensureMetaTable()
	return db.setSchemaVersion(SchemaVersionCurrent)
}

func (db *DB) Existed() bool {
	return db.existed
}

func (db *DB) Path() string {
	return db.path
}
