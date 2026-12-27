package server

import (
	"testing"

	"Mugen/pkg/agent"
	"Mugen/pkg/db"
)

func TestRestoreQueuedJobs_afterRestart(t *testing.T) {
	database, err := db.DatabaseNew(t.TempDir() + "/replay.db")
	if err != nil {
		t.Fatal(err)
	}
	if database.SchemaVersion() != db.SchemaVersionCurrent {
		t.Fatalf("schema = %d want %d", database.SchemaVersion(), db.SchemaVersionCurrent)
	}

	ts := &Teamserver{DB: database}
	ag := &agent.Agent{
		NameID:    "aabbccdd",
		DisplayID: "DN-AABBCCDD",
		Info:      &agent.AgentInfo{MagicValue: agent.DEMON_MAGIC_VALUE},
	}
	ts.AgentAdd(ag)

	job := agent.Job{
		Command:     agent.COMMAND_SLEEP,
		RequestID:   7,
		TaskID:      "replay01",
		CommandLine: "sleep 1",
		Data:        []interface{}{uint32(1)},
	}
	wire, err := agent.MarshalJob(job)
	if err != nil {
		t.Fatal(err)
	}
	_ = database.TaskAdd("replay01", "aabbccdd", "Demon", "alice", "sleep 1", "01/01/2026 00:00:00")
	_ = database.TaskSetJobWire("replay01", wire)

	ts2 := &Teamserver{DB: database}
	ts2.AgentAdd(&agent.Agent{
		NameID:    "aabbccdd",
		DisplayID: "DN-AABBCCDD",
		Info:      &agent.AgentInfo{MagicValue: agent.DEMON_MAGIC_VALUE},
	})
	if n := ts2.restoreQueuedJobs(); n != 1 {
		t.Fatalf("restored = %d want 1", n)
	}
	q := ts2.Agents.Agents[0].QueuedJobsSnapshot()
	if len(q) != 1 || q[0].TaskID != "replay01" {
		t.Fatalf("queue = %+v", q)
	}
}

func TestRestoreQueuedJobs_replaysSentWithJobWire(t *testing.T) {
	database, err := db.DatabaseNew(t.TempDir() + "/sent-replay.db")
	if err != nil {
		t.Fatal(err)
	}
	ts := &Teamserver{DB: database}
	ag := &agent.Agent{
		NameID: "aabbccdd",
		Info:   &agent.AgentInfo{MagicValue: agent.DEMON_MAGIC_VALUE},
	}
	ts.AgentAdd(ag)

	job := agent.Job{Command: agent.COMMAND_SLEEP, TaskID: "sent01", RequestID: 1}
	wire, err := agent.MarshalJob(job)
	if err != nil {
		t.Fatal(err)
	}
	_ = database.TaskAdd("sent01", "aabbccdd", "Demon", "alice", "sleep", "01/01/2026 00:00:00")
	_ = database.TaskSetJobWire("sent01", wire)
	_ = database.TaskAdvanceStatus("sent01", "sent", "01/01/2026 00:01:00")

	ts2 := &Teamserver{DB: database}
	ts2.AgentAdd(&agent.Agent{NameID: "aabbccdd", Info: &agent.AgentInfo{MagicValue: agent.DEMON_MAGIC_VALUE}})
	if n := ts2.restoreQueuedJobs(); n != 1 {
		t.Fatalf("restored = %d want 1", n)
	}
	row := database.TaskGet("sent01")
	if row["Status"] != "queued" {
		t.Fatalf("status after rewind = %q", row["Status"])
	}
}