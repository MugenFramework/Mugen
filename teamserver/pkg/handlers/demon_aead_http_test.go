package handlers

import (
	"encoding/binary"
	"testing"

	"Mugen/pkg/agent"
)

func buildDemonHTTPBodyAEAD(agentID uint32, key []byte, seq uint64, command, requestID uint32) []byte {
	inner := make([]byte, 8)
	binary.LittleEndian.PutUint32(inner[0:4], command)
	binary.LittleEndian.PutUint32(inner[4:8], requestID)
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
	return append(append(append(writeBE(size), writeBE(agent.DEMON_MAGIC_VALUE)...), writeBE(agentID)...), frame...)
}

func TestDemonHTTP_AEADv2GetJob(t *testing.T) {
	const id = uint32(0xdeadbeef)
	key := make([]byte, 32)
	for i := range key {
		key[i] = 0x11
	}
	a := &agent.Agent{
		NameID:    "deadbeef",
		DisplayID: "DN-DEADBEEF",
		Info:      &agent.AgentInfo{MagicValue: agent.DEMON_MAGIC_VALUE},
	}
	a.Encryption.AESKey = key
	a.Encryption.AESIv = bytesRepeat(16, 0x22)

	ts := &recordingTeamserver{agentID: int(id), instance: a}
	body := buildDemonHTTPBodyAEAD(id, key, 1, agent.COMMAND_GET_JOB, 3)

	resp, ok := parseAgentRequest(ts, body, "198.51.100.3", "test [HTTP]")
	if !ok {
		t.Fatal("parseAgentRequest failed")
	}
	if resp.Len() == 0 {
		t.Fatal("empty response")
	}
	if !a.DemonUsesAEAD {
		t.Fatal("expected AEAD session")
	}
	if resp.Bytes()[0] != agent.TenguFrameAEADv2 {
		t.Fatalf("response version %x", resp.Bytes()[0])
	}
}

func bytesRepeat(n int, b byte) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = b
	}
	return out
}