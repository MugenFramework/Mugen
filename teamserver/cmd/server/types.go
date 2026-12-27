package server

import (
	"Mugen/pkg/agent"
	"Mugen/pkg/db"
	"Mugen/pkg/packager"
	"Mugen/pkg/profile"
	"Mugen/pkg/service"
	"Mugen/pkg/webhook"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type Listener struct {
	Name   string
	Type   int
	Config any
}

type Client struct {
	ClientID      string
	Username      string
	GlobalIP      string
	ClientVersion string
	Connection    *websocket.Conn
	Packager      *packager.Packager
	Authenticated bool
	SessionID     string
	Mutex         sync.Mutex

	OperatorSessionKey  []byte
	OperatorSendSeq     uint64
	OperatorRecvSeq     uint64
	OperatorWSAEADActive bool
}

type Users struct {
	Name     string
	Password string
	Hashed   bool
	Online   bool
}

type serverFlags struct {
	Host string
	Port string

	Profile  string
	Verbose  bool
	Debug    bool
	DebugDev bool
	SendLogs bool
	Default  bool
}

type utilFlags struct {
	NoBanner bool
	Debug    bool
	Verbose  bool

	Test bool

	ListOperators bool
}

type TeamserverFlags struct {
	Server serverFlags
	Util   utilFlags
}

type Endpoint struct {
	Endpoint string
	Function func(ctx *gin.Context)
}

type Teamserver struct {
	Flags        TeamserverFlags
	Profile      *profile.Profile
	Clients      sync.Map // map[string]*Client
	Users        []Users
	EventsList   []packager.Package
	Service      *service.Service
	WebHooks     *webhook.WebHook
	DB             *db.DB
	ResourcesDir   string
	CurrentTaskID  sync.Map // map[agentID]taskID - tâche en cours par agent

	Server struct {
		Path   string
		Engine *gin.Engine
	}

	Agents    agent.Agents
	Listeners []*Listener
	Endpoints []*Endpoint

	Settings struct {
		Compiler64 string
		Compiler32 string
		Nasm       string
	}

	OperatorAuthBackoff *operatorAuthBackoff

	// TeamserverTLSFingerprint is the SHA-256 pin of the operator WebSocket TLS cert (colon-separated).
	TeamserverTLSFingerprint string

	EncryptTenguInitResponse bool
	RequireOperatorSessionKEX bool
	TenguInitPSKBytes       []byte
}
