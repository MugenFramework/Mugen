package agent

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"Mugen/pkg/packager"
)

type stubTeamServer struct{}

func (stubTeamServer) GetDotNetPipeTemplate() string { return `\\.\pipe\%x-%x-%x` }
func (stubTeamServer) AgentUpdate(*Agent)                                  {}
func (stubTeamServer) Died(*Agent)                                         {}
func (stubTeamServer) ParentOf(*Agent) (int, error)                        { return 0, nil }
func (stubTeamServer) LinksOf(*Agent) []int                                { return nil }
func (stubTeamServer) LinkRemove(*Agent, *Agent, bool)                     {}
func (stubTeamServer) LinkAdd(*Agent, *Agent) error                        { return nil }
func (stubTeamServer) AgentHasDied(*Agent) bool                            { return false }
func (stubTeamServer) AgentAdd(*Agent) []*Agent                            { return nil }
func (stubTeamServer) PythonModuleCallback(string, string, int, map[string]string) {}
func (stubTeamServer) AgentSendNotify(*Agent)                              {}
func (stubTeamServer) AgentCallbackSize(*Agent, int)                       {}
func (stubTeamServer) AgentInstance(int) *Agent                            { return nil }
func (stubTeamServer) AgentLastTimeCalled(string, string, int, int, int64, int32) {}
func (stubTeamServer) AgentExist(int) bool                                 { return false }
func (stubTeamServer) AgentConsole(string, int, map[string]string)         {}
func (stubTeamServer) TaskMarkSent([]Job)                                  {}
func (stubTeamServer) EventAppend(packager.Package) []packager.Package     { return nil }
func (stubTeamServer) EventBroadcast(string, packager.Package)             {}
func (stubTeamServer) EventNewDemon(*Agent) packager.Package               { return packager.Package{} }
func (stubTeamServer) EventAgentMark(string, string)                       {}
func (stubTeamServer) EventAgentUpdate(string, string)                     {}
func (stubTeamServer) EventListenerError(string, error)                    {}
func (stubTeamServer) ListenerAdd(string, int, any) packager.Package       { return packager.Package{} }
func (stubTeamServer) ServiceAgent(int) ServiceAgentInterface              { return nil }
func (stubTeamServer) ServiceAgentExist(int) bool                          { return false }
func (stubTeamServer) SendLogs() bool                                      { return false }
func (stubTeamServer) TenguEncryptInitResponse() bool                    { return false }
func (stubTeamServer) TenguInitPSK() []byte                              { return nil }

var _ TeamServer = stubTeamServer{}

func TestAssemblyInlineExecuteJobNoFork(t *testing.T) {
	a := &Agent{Info: &AgentInfo{ProcessPID: 100, ProcessTID: 200}}
	opts := map[string]interface{}{
		"Binary":    base64.StdEncoding.EncodeToString([]byte{0x4d, 0x5a}),
		"Arguments": "",
	}
	job, err := a.TaskPrepare(COMMAND_ASSEMBLY_INLINE_EXECUTE, opts, nil, "c1", stubTeamServer{})
	if err != nil {
		t.Fatalf("TaskPrepare: %v", err)
	}
	if len(job.Data) != 6 {
		t.Fatalf("job.Data len=%d want 6 (incl. fork=0)", len(job.Data))
	}
	if fork, ok := job.Data[5].(int); !ok || fork != 0 {
		t.Fatalf("fork field=%v want 0", job.Data[5])
	}
}

func TestAssemblyInlineExecuteJobForkMissingHost(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "payloads", "DotnetHost"), 0755); err != nil {
		t.Fatal(err)
	}
	wd, _ := os.Getwd()
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(wd)

	a := &Agent{Info: &AgentInfo{ProcessPID: 100, ProcessTID: 200}}
	opts := map[string]interface{}{
		"Binary":    base64.StdEncoding.EncodeToString([]byte{0x4d, 0x5a}),
		"Arguments": "",
		"Fork":      "true",
	}
	_, err := a.TaskPrepare(COMMAND_ASSEMBLY_INLINE_EXECUTE, opts, nil, "c1", stubTeamServer{})
	if err == nil {
		t.Fatal("expected error when DotnetHost.x64.dll is missing")
	}
}

func TestAssemblyInlineExecuteJobForkOK(t *testing.T) {
	root := t.TempDir()
	hostDir := filepath.Join(root, "payloads", "DotnetHost")
	if err := os.MkdirAll(hostDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hostDir, "DotnetHost.x64.dll"), []byte("MZHOST"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "payloads", "DllLdr.x64.bin"), []byte("KAYN"), 0644); err != nil {
		t.Fatal(err)
	}
	wd, _ := os.Getwd()
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(wd)

	a := &Agent{Info: &AgentInfo{ProcessPID: 100, ProcessTID: 200}}
	opts := map[string]interface{}{
		"Binary":    base64.StdEncoding.EncodeToString([]byte{0x4d, 0x5a, 0x90}),
		"Arguments": "foo",
		"Fork":      "true",
	}
	job, err := a.TaskPrepare(COMMAND_ASSEMBLY_INLINE_EXECUTE, opts, nil, "c1", stubTeamServer{})
	if err != nil {
		t.Fatalf("TaskPrepare: %v", err)
	}
	if len(job.Data) != 8 {
		t.Fatalf("job.Data len=%d want 8", len(job.Data))
	}
	if fork, ok := job.Data[5].(int); !ok || fork != 1 {
		t.Fatalf("fork=%v want 1", job.Data[5])
	}
	if hostID, ok := job.Data[6].(uint32); !ok || hostID == 0 {
		t.Fatalf("host mem id=%v", job.Data[6])
	}
	ldr, ok := job.Data[7].([]byte)
	if !ok || string(ldr) != "KAYN" {
		t.Fatalf("dll ldr=%v", job.Data[7])
	}
}