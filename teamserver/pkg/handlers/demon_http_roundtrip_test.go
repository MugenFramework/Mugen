package handlers

import (
	"encoding/binary"
	"testing"

	"Mugen/pkg/agent"
	"Mugen/pkg/packager"
)

type recordingTeamserver struct {
	agentID    int
	instance   *agent.Agent
	sentJobs   []agent.Job
	gotSent    bool
	initPSK    []byte
}

func (r *recordingTeamserver) AgentExist(id int) bool { return id == r.agentID }
func (r *recordingTeamserver) AgentInstance(id int) *agent.Agent {
	if id == r.agentID {
		return r.instance
	}
	return nil
}
func (r *recordingTeamserver) TaskMarkSent(jobs []agent.Job) {
	r.gotSent = true
	r.sentJobs = append([]agent.Job(nil), jobs...)
}

func (r *recordingTeamserver) AgentUpdate(*agent.Agent)                          {}
func (r *recordingTeamserver) Died(*agent.Agent)                                 {}
func (r *recordingTeamserver) ParentOf(*agent.Agent) (int, error)                { return 0, nil }
func (r *recordingTeamserver) LinksOf(*agent.Agent) []int                        { return nil }
func (r *recordingTeamserver) LinkRemove(*agent.Agent, *agent.Agent, bool)       {}
func (r *recordingTeamserver) LinkAdd(*agent.Agent, *agent.Agent) error          { return nil }
func (r *recordingTeamserver) AgentHasDied(*agent.Agent) bool                    { return false }
func (r *recordingTeamserver) AgentAdd(*agent.Agent) []*agent.Agent              { return nil }
func (r *recordingTeamserver) PythonModuleCallback(string, string, int, map[string]string) {}
func (r *recordingTeamserver) AgentSendNotify(*agent.Agent)                      {}
func (r *recordingTeamserver) AgentCallbackSize(*agent.Agent, int)               {}
func (r *recordingTeamserver) AgentLastTimeCalled(string, string, int, int, int64, int32) {}
func (r *recordingTeamserver) AgentConsole(string, int, map[string]string)         {}
func (r *recordingTeamserver) EventAppend(packager.Package) []packager.Package     { return nil }
func (r *recordingTeamserver) EventBroadcast(string, packager.Package)           {}
func (r *recordingTeamserver) EventNewDemon(*agent.Agent) packager.Package        { return packager.Package{} }
func (r *recordingTeamserver) EventAgentMark(string, string)                     {}
func (r *recordingTeamserver) EventAgentUpdate(string, string)                   {}
func (r *recordingTeamserver) EventListenerError(string, error)                  {}
func (r *recordingTeamserver) ListenerAdd(string, int, any) packager.Package      { return packager.Package{} }
func (r *recordingTeamserver) ServiceAgent(int) agent.ServiceAgentInterface      { return nil }
func (r *recordingTeamserver) ServiceAgentExist(int) bool                        { return false }
func (r *recordingTeamserver) GetDotNetPipeTemplate() string                     { return "" }
func (r *recordingTeamserver) SendLogs() bool                                    { return false }
func (r *recordingTeamserver) TenguEncryptInitResponse() bool                    { return false }
func (r *recordingTeamserver) TenguInitPSK() []byte                              { return r.initPSK }

var _ agent.TeamServer = (*recordingTeamserver)(nil)

func demonGetJobRequest(agentID uint32, requestID uint32) []byte {
	writeBE32 := func(v uint32) []byte {
		var b [4]byte
		binary.BigEndian.PutUint32(b[:], v)
		return b[:]
	}
	body := append(writeBE32(agent.COMMAND_GET_JOB), writeBE32(requestID)...)
	size := uint32(4 + 4 + 4 + len(body))
	pkt := append(append(append(writeBE32(size), writeBE32(agent.DEMON_MAGIC_VALUE)...), writeBE32(agentID)...), body...)
	return pkt
}

func TestDemonHTTP_InitPSKBody_opens(t *testing.T) {
	psk := make([]byte, 32)
	for i := range psk {
		psk[i] = 0x3c
	}
	inner := append(beU32Demon(agent.DEMON_INIT), beU32Demon(0)...)
	inner = append(inner, make([]byte, 32+16)...)
	sealed, err := agent.TenguSealInitBody(psk, inner)
	if err != nil {
		t.Fatal(err)
	}
	const id = uint32(0xdec0de01)
	size := uint32(4 + 4 + 4 + len(sealed))
	body := append(append(append(beU32Demon(size), beU32Demon(agent.DEMON_MAGIC_VALUE)...), beU32Demon(id)...), sealed...)

	ts := &recordingTeamserver{initPSK: psk}
	_, ok := parseAgentRequest(ts, body, "203.0.113.20", "lab [HTTP]")
	if ok {
		t.Fatal("expected register fail on minimal INIT inner")
	}
}

func beU32Demon(v uint32) []byte {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], v)
	return b[:]
}

func TestDemonHTTPGetJob_deliversQueuedTask(t *testing.T) {
	const id = uint32(0xabcdef01)
	a := &agent.Agent{
		NameID:    "abcdef01",
		DisplayID: "abcdef01",
		Info:      &agent.AgentInfo{MagicValue: agent.DEMON_MAGIC_VALUE},
	}
	a.Encryption.AESKey = []byte("0123456789abcdef")
	a.Encryption.AESIv = []byte("fedcba9876543210")

	taskID := "roundtrip01"
	a.AddJobToQueue(agent.Job{
		Command:   agent.COMMAND_SLEEP,
		RequestID: 7,
		TaskID:    taskID,
		Data:      []interface{}{uint32(1)},
	})

	ts := &recordingTeamserver{agentID: int(id), instance: a}
	body := demonGetJobRequest(id, 99)

	resp, ok := parseAgentRequest(ts, body, "203.0.113.7", "test [HTTP]")
	if !ok {
		t.Fatal("parseAgentRequest failed")
	}
	if resp.Len() == 0 {
		t.Fatal("empty HTTP response body")
	}
	if !ts.gotSent {
		t.Fatal("TaskMarkSent not called")
	}
	if len(ts.sentJobs) != 1 || ts.sentJobs[0].TaskID != taskID {
		t.Fatalf("sent jobs: %+v", ts.sentJobs)
	}
	if a.HasQueuedJobs() {
		t.Fatal("job should be dequeued")
	}
}