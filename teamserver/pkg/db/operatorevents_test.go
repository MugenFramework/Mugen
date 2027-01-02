package db

import "testing"

func TestOperatorEventAdd_andList(t *testing.T) {
	d, err := DatabaseNew(t.TempDir() + "/opev.db")
	if err != nil {
		t.Fatal(err)
	}
	row, err := d.OperatorEventAdd("alice", OpEventTaskCreate, "deadbeef", `{"task_id":"t1"}`)
	if err != nil {
		t.Fatal(err)
	}
	if row["Kind"] != OpEventTaskCreate {
		t.Fatalf("row: %v", row)
	}
	list := d.OperatorEventList(10, "")
	if len(list) != 1 || list[0]["Operator"] != "alice" {
		t.Fatalf("list: %v", list)
	}
	filtered := d.OperatorEventList(10, "missing")
	if len(filtered) != 0 {
		t.Fatalf("expected empty filter, got %v", filtered)
	}
}