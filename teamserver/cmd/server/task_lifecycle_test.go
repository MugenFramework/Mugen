package server

import (
	"strings"
	"testing"

	"Mugen/pkg/agent"
	"Mugen/pkg/db"
)

func TestTeamserverTaskLifecycle_dbRoundTrip(t *testing.T) {
	database, err := db.DatabaseNew(t.TempDir() + "/lifecycle.db")
	if err != nil {
		t.Fatal(err)
	}
	ts := &Teamserver{DB: database}

	const (
		taskID  = "abcd0001"
		agentID = "deadbeef"
	)
	ts.TaskRecord(taskID, agentID, "Demon", "alice", "sleep 1")

	row := ts.DB.TaskGet(taskID)
	if row == nil || row["Status"] != "queued" {
		t.Fatalf("after record: %v", row)
	}

	ts.TaskMarkSent([]agent.Job{{
		TaskID:  taskID,
		Command: agent.COMMAND_SLEEP,
	}})

	row = ts.DB.TaskGet(taskID)
	if row["Status"] != "sent" {
		t.Fatalf("after mark sent: %v", row)
	}

	ts.noteTaskConsole(taskID, map[string]string{
		"Type":    "Info",
		"Message": "Started sleep",
	})
	row = ts.DB.TaskGet(taskID)
	if row["Status"] != "processing" {
		t.Fatalf("after started: %v", row)
	}

	ts.noteTaskConsole(taskID, map[string]string{
		"Type":    "Info",
		"Message": "Sleeping...",
	})
	row = ts.DB.TaskGet(taskID)
	if row["Status"] != "processing" {
		t.Fatalf("telemetry should not complete task: %v", row)
	}

	ts.noteTaskConsole(taskID, map[string]string{
		"Type":    "Good",
		"Message": "Sleep finished",
		"Output":  "ok",
	})
	row = ts.DB.TaskGet(taskID)
	if row["Status"] != "completed" {
		t.Fatalf("after result: %v", row)
	}
	if !strings.Contains(row["Output"], "ok") {
		t.Fatalf("output = %q", row["Output"])
	}
}