package server

import (
	"strings"
	"testing"

	"Mugen/pkg/agent"
	"Mugen/pkg/db"
)

func TestDied_failsOpenTasksAndClearsQueue(t *testing.T) {
	database, err := db.DatabaseNew(t.TempDir() + "/died.db")
	if err != nil {
		t.Fatal(err)
	}
	ts := &Teamserver{DB: database}

	ag := &agent.Agent{
		NameID:    "deadbeef",
		DisplayID: "DN-deadbeef",
		Active:    true,
		Info:      &agent.AgentInfo{MagicValue: agent.DEMON_MAGIC_VALUE},
	}
	ag.AddJobToQueue(agent.Job{TaskID: "q1", Command: agent.COMMAND_SLEEP})

	ts.TaskRecord("hist1", ag.NameID, "Demon", "alice", "whoami")
	ts.TaskRecord("hist2", ag.DisplayID, "Demon", "bob", "sleep")

	ts.Died(ag)

	if ag.HasQueuedJobs() {
		t.Fatal("JobQueue should be empty after Died")
	}
	if ag.Active {
		t.Fatal("agent should be inactive")
	}

	row := ts.DB.TaskGet("hist1")
	if row == nil || row["Status"] != "error" {
		t.Fatalf("hist1: %v", row)
	}
	if !strings.Contains(row["Output"], "marked dead") {
		t.Fatalf("output = %q", row["Output"])
	}

	row2 := ts.DB.TaskGet("hist2")
	if row2 == nil || row2["Status"] != "error" {
		t.Fatalf("hist2: %v", row2)
	}
}