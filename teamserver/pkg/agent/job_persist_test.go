package agent

import "testing"

func TestMarshalJob_roundTrip(t *testing.T) {
	t.Parallel()
	in := Job{
		Command:     COMMAND_SLEEP,
		RequestID:   42,
		TaskID:      "task01",
		CommandLine: "sleep 1",
		Data:        []interface{}{uint32(5), "hello", []byte{1, 2}},
		Payload:     []byte{9, 9},
	}
	wire, err := MarshalJob(in)
	if err != nil {
		t.Fatal(err)
	}
	out, err := UnmarshalJob(wire)
	if err != nil {
		t.Fatal(err)
	}
	if out.Command != in.Command || out.TaskID != in.TaskID || out.RequestID != in.RequestID {
		t.Fatalf("header mismatch: %+v", out)
	}
	if len(out.Data) != 3 {
		t.Fatalf("data len = %d", len(out.Data))
	}
}