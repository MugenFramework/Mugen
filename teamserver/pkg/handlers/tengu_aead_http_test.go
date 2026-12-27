package handlers

import (
	"encoding/binary"
	"testing"

	"Mugen/pkg/agent"
)

func buildTenguHTTPBody(agentID uint32, key []byte, seq uint64, command, requestID uint32) []byte {
	inner := make([]byte, 8)
	binary.BigEndian.PutUint32(inner[0:4], command)
	binary.BigEndian.PutUint32(inner[4:8], requestID)
	frame, err := agent.TenguAEADv2Seal(key, seq, inner)
	if err != nil {
		panic(err)
	}
	writeBE := func(v uint32) []byte {
		var b [4]byte
		binary.BigEndian.PutUint32(b[:], v)
		return b[:]
	}
	size := uint32(4 + 4 + 4 + len(frame))
	return append(append(append(writeBE(size), writeBE(agent.TENGU_MAGIC_VALUE)...), writeBE(agentID)...), frame...)
}

func TestTenguHTTP_AEADv2GetJob(t *testing.T) {
	const id = uint32(0xa1b2c3d4)
	key := make([]byte, 32)
	for i := range key {
		key[i] = 0x42
	}
	a := &agent.Agent{
		NameID:    "a1b2c3d4",
		DisplayID: "TU-a1b2c3d4",
		Info:      &agent.AgentInfo{MagicValue: agent.TENGU_MAGIC_VALUE},
	}
	a.Encryption.ChaCha20Key = key

	ts := &recordingTeamserver{agentID: int(id), instance: a}
	body := buildTenguHTTPBody(id, key, 1, agent.COMMAND_GET_JOB, 7)

	resp, ok := parseAgentRequest(ts, body, "198.51.100.2", "test [HTTP]")
	if !ok {
		t.Fatal("parseAgentRequest failed")
	}
	if resp.Len() == 0 {
		t.Fatal("empty response")
	}
	if !a.TenguUsesAEAD {
		t.Fatal("session should upgrade to AEAD")
	}
	if resp.Bytes()[0] != agent.TenguFrameAEADv2 {
		t.Fatalf("response version %x", resp.Bytes()[0])
	}
}