package db

import (
	"testing"
)

func TestTaskAdvanceStatus_lifecycle(t *testing.T) {
	d, err := DatabaseNew(t.TempDir() + "/tasks.db")
	if err != nil {
		t.Fatal(err)
	}
	const taskID = "t-001"
	if err := d.TaskAdd(taskID, "deadbeef", "Demon", "alice", "sleep 1", "2026-01-01 00:00:00"); err != nil {
		t.Fatal(err)
	}

	row := d.TaskGet(taskID)
	if row == nil || row["Status"] != "queued" {
		t.Fatalf("initial status = %v", row)
	}

	if !d.TaskAdvanceStatus(taskID, "sent", "2026-01-01 00:00:01") {
		t.Fatal("expected sent transition")
	}
	row = d.TaskGet(taskID)
	if row["Status"] != "sent" || row["SentAt"] == "" {
		t.Fatalf("after sent: %v", row)
	}

	if !d.TaskAdvanceStatus(taskID, "processing", "2026-01-01 00:00:02") {
		t.Fatal("expected processing")
	}

	_ = d.TaskAppendOutput(taskID, "line1\n")
	if !d.TaskAdvanceStatus(taskID, "completed", "2026-01-01 00:00:03") {
		t.Fatal("expected completed")
	}
	row = d.TaskGet(taskID)
	if row["Status"] != "completed" || row["Output"] != "line1\n" {
		t.Fatalf("final row: %v", row)
	}

	// Terminal state is sticky except error always wins.
	if d.TaskAdvanceStatus(taskID, "sent", "2026-01-01 00:00:99") {
		t.Fatal("should not regress from completed")
	}
}

func TestTaskAdvanceStatus_errorWins(t *testing.T) {
	d, err := DatabaseNew(t.TempDir() + "/tasks.db")
	if err != nil {
		t.Fatal(err)
	}
	_ = d.TaskAdd("t-err", "a1", "Demon", "bob", "bad", "ts")
	_ = d.TaskAdvanceStatus("t-err", "sent", "t1")
	if !d.TaskAdvanceStatus("t-err", "error", "t2") {
		t.Fatal("expected error")
	}
	if d.TaskAdvanceStatus("t-err", "completed", "t3") {
		t.Fatal("error should block completed")
	}
}

func TestTaskFailOpenForAgent(t *testing.T) {
	d, err := DatabaseNew(t.TempDir() + "/fail.db")
	if err != nil {
		t.Fatal(err)
	}
	_ = d.TaskAdd("open1", "a1", "Demon", "op", "cmd", "ts")
	_ = d.TaskAdvanceStatus("open1", "sent", "ts2")
	_ = d.TaskAdd("done1", "a1", "Demon", "op", "cmd2", "ts")
	_ = d.TaskAdvanceStatus("done1", "completed", "ts3")

	ids := d.TaskFailOpenForAgent("a1", "ts4")
	if len(ids) != 1 || ids[0] != "open1" {
		t.Fatalf("failed ids = %v", ids)
	}
	if row := d.TaskGet("done1"); row["Status"] != "completed" {
		t.Fatalf("completed task changed: %v", row)
	}
}

func TestTaskAppendOutput_skipsTerminal(t *testing.T) {
	d, err := DatabaseNew(t.TempDir() + "/term.db")
	if err != nil {
		t.Fatal(err)
	}
	const taskID = "t-done"
	_ = d.TaskAdd(taskID, "a1", "Demon", "op", "cmd", "ts")
	_ = d.TaskAppendOutput(taskID, "once\n")
	_ = d.TaskAdvanceStatus(taskID, "completed", "ts2")
	if err := d.TaskAppendOutput(taskID, "dup\n"); err != nil {
		t.Fatal(err)
	}
	row := d.TaskGet(taskID)
	if row["Output"] != "once\n" {
		t.Fatalf("duplicate append after completed: %q", row["Output"])
	}
}

func TestStatusFromOutput(t *testing.T) {
	if got := StatusFromOutput(map[string]string{"Type": "Info", "Message": "Tasked agent to sleep"}); got != "" {
		t.Fatalf("tasked ack: %q", got)
	}
	if got := StatusFromOutput(map[string]string{"Type": "Info", "Message": "Started sleep"}); got != "processing" {
		t.Fatalf("started: %q", got)
	}
	if got := StatusFromOutput(map[string]string{"Type": "Good", "Message": "done"}); got != "completed" {
		t.Fatalf("good: %q", got)
	}
	if got := StatusFromOutput(map[string]string{"Type": "Info", "Message": "50% complete"}); got != "" {
		t.Fatalf("telemetry info should not change status: %q", got)
	}
}

func TestTaskHistory_retainedWhenAgentRowRemoved(t *testing.T) {
	d, err := DatabaseNew(t.TempDir() + "/retain.db")
	if err != nil {
		t.Fatal(err)
	}
	const agentID = 0xdeadbeef
	_ = d.TaskAdd("keep-me", "deadbeef", "Demon", "op", "dir", TaskServerTimeUTC())
	if err := d.AgentRemove(agentID); err != nil {
		t.Fatal(err)
	}
	if row := d.TaskGet("keep-me"); row == nil {
		t.Fatal("task row should survive AgentRemove")
	}
}