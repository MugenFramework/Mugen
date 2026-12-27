package db

import "testing"

// rewindLegacyAgentsTable simulates an older on-disk TS_Agents layout and forces
// runMigrations to apply on the next DatabaseNew open.
func rewindLegacyAgentsTable(t *testing.T, path string, agentsCreateSQL string) {
	t.Helper()

	legacy, err := DatabaseNew(path)
	if err != nil {
		t.Fatalf("DatabaseNew: %v", err)
	}
	if _, err := legacy.db.Exec(`DROP TABLE IF EXISTS "TS_Agents"`); err != nil {
		t.Fatalf("drop TS_Agents: %v", err)
	}
	if _, err := legacy.db.Exec(agentsCreateSQL); err != nil {
		t.Fatalf("create legacy TS_Agents: %v", err)
	}
	if _, err := legacy.db.Exec(`DELETE FROM TS_Meta WHERE Key = ?`, schemaMetaKey); err != nil {
		t.Fatalf("clear schema version: %v", err)
	}
	legacy.db.Close()
}