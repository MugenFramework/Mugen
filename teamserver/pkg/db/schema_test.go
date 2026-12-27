package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewDatabase_setsSchemaVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fresh.db")
	d, err := DatabaseNew(path)
	if err != nil {
		t.Fatal(err)
	}
	if v := d.SchemaVersion(); v != SchemaVersionCurrent {
		t.Fatalf("schema version = %d, want %d", v, SchemaVersionCurrent)
	}
}

func TestLegacyDatabase_migratesAndBacksUp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "legacy.db")

	rewindLegacyAgentsTable(t, path, legacyAgentsSchema)

	reopened, err := DatabaseNew(path)
	if err != nil {
		t.Fatal(err)
	}
	if reopened.SchemaVersion() != SchemaVersionCurrent {
		t.Fatalf("version after migrate = %d", reopened.SchemaVersion())
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var foundBackup bool
	for _, e := range entries {
		if strings.Contains(e.Name(), ".pre-migrate-") && strings.HasSuffix(e.Name(), ".bak") {
			foundBackup = true
			break
		}
	}
	if !foundBackup {
		t.Fatal("expected pre-migrate .bak next to mugen.db")
	}

	reopened.db.Close()
	again, err := DatabaseNew(path)
	if err != nil {
		t.Fatal(err)
	}
	if again.SchemaVersion() != SchemaVersionCurrent {
		t.Fatalf("second open version = %d", again.SchemaVersion())
	}
	if dir2, _ := os.ReadDir(dir); len(dir2) < 2 {
		// still only one backup from first migration
	}
}