package handlers

import (
	"bytes"
	"encoding/binary"
	"net/http"
	"strconv"
	"net/http/httptest"
	"testing"

	"Mugen/pkg/agent"
	"Mugen/pkg/common/parser"
	"Mugen/pkg/packager"

	"github.com/gin-gonic/gin"
)

type tenguRegisterTeamserver struct {
	registered *agent.Agent
	agentID    int
	initPSK    []byte
}

func (t *tenguRegisterTeamserver) AgentExist(id int) bool {
	return t.registered != nil && id == t.agentID
}
func (t *tenguRegisterTeamserver) AgentInstance(id int) *agent.Agent {
	if t.AgentExist(id) {
		return t.registered
	}
	return nil
}
func (t *tenguRegisterTeamserver) AgentAdd(a *agent.Agent) []*agent.Agent {
	t.registered = a
	if id, err := parseAgentIDHex(a.NameID); err == nil {
		t.agentID = id
	}
	return nil
}
func (t *tenguRegisterTeamserver) AgentSendNotify(*agent.Agent) {}

func (t *tenguRegisterTeamserver) AgentUpdate(*agent.Agent)                          {}
func (t *tenguRegisterTeamserver) Died(*agent.Agent)                                 {}
func (t *tenguRegisterTeamserver) ParentOf(*agent.Agent) (int, error)                { return 0, nil }
func (t *tenguRegisterTeamserver) LinksOf(*agent.Agent) []int                        { return nil }
func (t *tenguRegisterTeamserver) LinkRemove(*agent.Agent, *agent.Agent, bool)       {}
func (t *tenguRegisterTeamserver) LinkAdd(*agent.Agent, *agent.Agent) error          { return nil }
func (t *tenguRegisterTeamserver) AgentHasDied(*agent.Agent) bool                   { return false }
func (t *tenguRegisterTeamserver) TaskMarkSent([]agent.Job)                          {}
func (t *tenguRegisterTeamserver) PythonModuleCallback(string, string, int, map[string]string) {}
func (t *tenguRegisterTeamserver) AgentCallbackSize(*agent.Agent, int)               {}
func (t *tenguRegisterTeamserver) AgentLastTimeCalled(string, string, int, int, int64, int32) {}
func (t *tenguRegisterTeamserver) AgentConsole(string, int, map[string]string)       {}
func (t *tenguRegisterTeamserver) EventAppend(packager.Package) []packager.Package   { return nil }
func (t *tenguRegisterTeamserver) EventBroadcast(string, packager.Package)           {}
func (t *tenguRegisterTeamserver) EventNewDemon(*agent.Agent) packager.Package       { return packager.Package{} }
func (t *tenguRegisterTeamserver) EventAgentMark(string, string)                     {}
func (t *tenguRegisterTeamserver) EventAgentUpdate(string, string)                   {}
func (t *tenguRegisterTeamserver) EventListenerError(string, error)                  {}
func (t *tenguRegisterTeamserver) ListenerAdd(string, int, any) packager.Package     { return packager.Package{} }
func (t *tenguRegisterTeamserver) ServiceAgent(int) agent.ServiceAgentInterface      { return nil }
func (t *tenguRegisterTeamserver) ServiceAgentExist(int) bool                        { return false }
func (t *tenguRegisterTeamserver) GetDotNetPipeTemplate() string                     { return "" }
func (t *tenguRegisterTeamserver) SendLogs() bool                                    { return false }
func (t *tenguRegisterTeamserver) TenguEncryptInitResponse() bool                    { return false }
func (t *tenguRegisterTeamserver) TenguInitPSK() []byte                              { return t.initPSK }

var _ agent.TeamServer = (*tenguRegisterTeamserver)(nil)

type tenguEncryptInitTeamserver struct {
	tenguRegisterTeamserver
	encryptInit bool
}

func (t *tenguEncryptInitTeamserver) TenguEncryptInitResponse() bool { return t.encryptInit }

func parseAgentIDHex(name string) (int, error) {
	id, err := strconv.ParseInt(name, 16, 32)
	return int(id), err
}

func beU32(v uint32) []byte {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], v)
	return b[:]
}

func bePrefixedString(s string) []byte {
	raw := []byte(s)
	return append(beU32(uint32(len(raw))), raw...)
}

// buildTenguInitHTTPBody constructs a cleartext Tengu INIT POST body (DEMON_INIT + metadata + key).
func buildTenguInitHTTPBody(agentID uint32, key []byte) []byte {
	inner := append(beU32(agent.DEMON_INIT), beU32(0)...)
	inner = append(inner, bePrefixedString("lab-host")...)
	inner = append(inner, bePrefixedString("lab-user")...)
	inner = append(inner, bePrefixedString("10.0.0.5")...)
	inner = append(inner, bePrefixedString("Linux")...)
	inner = append(inner, bePrefixedString("tengu")...)
	inner = append(inner, beU32(4242)...)
	inner = append(inner, beU32(4)...)
	inner = append(inner, beU32(0)...)
	if len(key) != 32 {
		key = make([]byte, 32)
	}
	inner = append(inner, key...)

	size := uint32(4 + 4 + 4 + len(inner))
	return append(append(append(beU32(size), beU32(agent.TENGU_MAGIC_VALUE)...), beU32(agentID)...), inner...)
}

func TestTenguHTTP_InitPSKBody(t *testing.T) {
	const id = uint32(0x10203040)
	key := bytes.Repeat([]byte{0x5a}, 32)
	psk := bytes.Repeat([]byte{0x99}, 32)
	plainInner := append([]byte{}, buildTenguInitHTTPBody(id, key)[12:]...)
	sealed, err := agent.TenguSealInitBody(psk, plainInner)
	if err != nil {
		t.Fatal(err)
	}
	size := uint32(4 + 4 + 4 + len(sealed))
	body := append(append(append(beU32(size), beU32(agent.TENGU_MAGIC_VALUE)...), beU32(id)...), sealed...)

	ts := &tenguRegisterTeamserver{initPSK: psk}
	resp, ok := parseAgentRequest(ts, body, "203.0.113.12", "lab [HTTP]")
	if !ok || ts.registered == nil {
		t.Fatal("register failed")
	}
	if !bytes.Equal(ts.registered.Encryption.ChaCha20Key, key) {
		t.Fatal("session key mismatch")
	}
	if resp.Len() != 4 {
		t.Fatalf("response len %d", resp.Len())
	}
}

func TestTenguHTTP_InitEncryptedResponse(t *testing.T) {
	const id = uint32(0xaabbccdd)
	key := bytes.Repeat([]byte{0x7e}, 32)
	body := buildTenguInitHTTPBody(id, key)

	ts := &tenguEncryptInitTeamserver{encryptInit: true}
	resp, ok := parseAgentRequest(ts, body, "203.0.113.11", "lab [HTTP]")
	if !ok {
		t.Fatal("parseAgentRequest failed")
	}
	if resp.Len() != 16 {
		t.Fatalf("encrypted init response len = %d", resp.Len())
	}
	dec, decOK := agent.TenguDecrypt(key, parser.NewParser(resp.Bytes()))
	if !decOK || dec.Length() < 4 {
		t.Fatal("failed to decrypt init response")
	}
	got := binary.LittleEndian.Uint32(dec.Buffer()[:4])
	if got != id {
		t.Fatalf("agent id = %x", got)
	}
}

func TestTenguHTTP_InitRegistersAgent(t *testing.T) {
	const id = uint32(0x11223344)
	key := bytes.Repeat([]byte{0xab}, 32)
	body := buildTenguInitHTTPBody(id, key)

	ts := &tenguRegisterTeamserver{}
	resp, ok := parseAgentRequest(ts, body, "203.0.113.9", "lab [HTTP]")
	if !ok {
		t.Fatal("parseAgentRequest failed")
	}
	if ts.registered == nil {
		t.Fatal("expected AgentAdd")
	}
	if ts.registered.DisplayID != "TU-11223344" {
		t.Fatalf("display id = %q", ts.registered.DisplayID)
	}
	if !bytes.Equal(ts.registered.Encryption.ChaCha20Key, key) {
		t.Fatal("ChaCha20 key mismatch")
	}
	if resp.Len() != 4 {
		t.Fatalf("init response len = %d", resp.Len())
	}
}

func TestHTTPTenguInit_checkIn(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const id = uint32(0x55667788)

	ts := &tenguRegisterTeamserver{}
	h := NewConfigHttp()
	h.Config.Name = "lab-http"
	h.Config.UserAgent = "Mozilla/Opera"
	h.Config.Uris = []string{"/api/v1"}
	h.Config.Headers = []string{"X-Request-Id: smoke"}
	h.Teamserver = ts
	h.GinEngine.POST("/*endpoint", h.request)

	body := buildTenguInitHTTPBody(id, bytes.Repeat([]byte{0xcd}, 32))
	req := httptest.NewRequest(http.MethodPost, "/api/v1", bytes.NewReader(body))
	req.Header.Set("User-Agent", "Mozilla/Opera")
	req.Header.Set("X-Request-Id", "smoke")
	req.RemoteAddr = "203.0.113.10:44321"

	w := httptest.NewRecorder()
	h.GinEngine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	if ts.registered == nil || ts.agentID != int(id) {
		t.Fatal("agent not registered via HTTP listener")
	}
}