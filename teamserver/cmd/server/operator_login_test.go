package server

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"Mugen/pkg/auth"
	"Mugen/pkg/common"
	"Mugen/pkg/db"
	"Mugen/pkg/packager"
	"Mugen/pkg/profile"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

func testOperatorProfile(plainPassword string) *profile.Profile {
	return &profile.Profile{
		Config: profile.MugenConfig{
			Operators: &profile.OperatorsBlock{
				Users: []profile.UsersBlock{
					{Name: "alice", Password: plainPassword},
				},
			},
		},
	}
}

func operatorLoginJSON(username, passwordHashHex string) []byte {
	pk := packager.Package{
		Head: packager.Head{
			Event: packager.Type.InitConnection.Type,
			User:  username,
			Time:  "test",
		},
		Body: packager.Body{
			SubEvent: packager.Type.InitConnection.OAuthRequest,
			Info: map[string]any{
				"User":           username,
				"Password":       passwordHashHex,
				"ClientVersion":  common.ClientProtocolVersion,
			},
		},
	}
	b, _ := json.Marshal(pk)
	return b
}

func TestClientAuthenticate_passwordKDF(t *testing.T) {
	kdf, err := auth.EncodeOperatorPasswordKDF("s3cret")
	if err != nil {
		t.Fatal(err)
	}
	ts := &Teamserver{
		Profile: &profile.Profile{
			Config: profile.MugenConfig{
				Operators: &profile.OperatorsBlock{
					Users: []profile.UsersBlock{
						{Name: "alice", PasswordKDF: kdf},
					},
				},
			},
		},
	}
	hash := auth.OperatorSha3Hex("s3cret")
	pk := packager.Package{
		Head: packager.Head{Event: packager.Type.InitConnection.Type, User: "alice"},
		Body: packager.Body{
			SubEvent: packager.Type.InitConnection.OAuthRequest,
			Info: map[string]any{
				"Password":      hash,
				"User":          "alice",
				"ClientVersion": common.ClientProtocolVersion,
			},
		},
	}
	if !ts.ClientAuthenticate(pk) {
		t.Fatal("expected success with PasswordKDF")
	}
}

func TestClientAuthenticate_legacyPassword(t *testing.T) {
	ts := &Teamserver{Profile: testOperatorProfile("s3cret")}
	hash := auth.OperatorSha3Hex("s3cret")
	pk := packager.Package{
		Head: packager.Head{Event: packager.Type.InitConnection.Type, User: "alice"},
		Body: packager.Body{
			SubEvent: packager.Type.InitConnection.OAuthRequest,
			Info: map[string]any{
				"Password":      hash,
				"User":          "alice",
				"ClientVersion": common.ClientProtocolVersion,
			},
		},
	}
	if !ts.ClientAuthenticate(pk) {
		t.Fatal("expected success")
	}
	pk.Body.Info["Password"] = auth.OperatorSha3Hex("wrong")
	if ts.ClientAuthenticate(pk) {
		t.Fatal("expected failure on bad password")
	}
}

func TestOperatorWebSocketLogin_e2e(t *testing.T) {
	gin.SetMode(gin.TestMode)

	database, err := db.DatabaseNew(t.TempDir() + "/e2e.db")
	if err != nil {
		t.Fatalf("db: %v", err)
	}

	ts := &Teamserver{
		DB:                  database,
		Profile:             testOperatorProfile("s3cret"),
		OperatorAuthBackoff: newOperatorAuthBackoff(),
	}

	engine := gin.New()
	engine.GET("/mugen/", func(c *gin.Context) {
		var upgr websocket.Upgrader
		ws, err := upgr.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			t.Errorf("upgrade: %v", err)
			return
		}
		configureOperatorWebSocket(ws)
		id := "e2e01"
		ts.Clients.Store(id, &Client{
			Connection: ws,
			GlobalIP:   "127.0.0.1:44000",
			Packager:   packager.NewPackager(),
		})
		go ts.handleRequest(id)
	})

	srv := httptest.NewServer(engine)
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/mugen/"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	login := operatorLoginJSON("alice", auth.OperatorSha3Hex("s3cret"))
	if err := conn.WriteMessage(websocket.BinaryMessage, login); err != nil {
		t.Fatalf("write login: %v", err)
	}

	_, resp, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read auth response: %v", err)
	}

	var pk packager.Package
	if err := json.Unmarshal(resp, &pk); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if pk.Body.SubEvent != packager.Type.InitConnection.Success {
		t.Fatalf("SubEvent = %d, want Success %d", pk.Body.SubEvent, packager.Type.InitConnection.Success)
	}

	_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
}

func TestOperatorWebSocketLogin_teamserverTLSInSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const fp = "AA:BB:CC:DD:EE:FF:00:11:22:33:44:55:66:77:88:99:AA:BB:CC:DD:EE:FF:00:11:22:33:44:55:66:77:88:99"

	database, err := db.DatabaseNew(t.TempDir() + "/tls-e2e.db")
	if err != nil {
		t.Fatal(err)
	}

	ts := &Teamserver{
		DB:                       database,
		Profile:                  testOperatorProfile("s3cret"),
		OperatorAuthBackoff:      newOperatorAuthBackoff(),
		TeamserverTLSFingerprint: fp,
	}

	engine := gin.New()
	engine.GET("/mugen/", func(c *gin.Context) {
		ws, err := (&websocket.Upgrader{}).Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}
		configureOperatorWebSocket(ws)
		id := "tls01"
		ts.Clients.Store(id, &Client{
			Connection: ws,
			GlobalIP:   "127.0.0.1:44001",
			Packager:   packager.NewPackager(),
		})
		go ts.handleRequest(id)
	})

	srv := httptest.NewServer(engine)
	defer srv.Close()

	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http")+"/mugen/", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	if err := conn.WriteMessage(websocket.BinaryMessage, operatorLoginJSON("alice", auth.OperatorSha3Hex("s3cret"))); err != nil {
		t.Fatal(err)
	}
	_, resp, err := conn.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	var pk packager.Package
	if err := json.Unmarshal(resp, &pk); err != nil {
		t.Fatal(err)
	}
	got, _ := pk.Body.Info["TeamserverTLS"].(string)
	if got != fp {
		t.Fatalf("TeamserverTLS = %q want %q", got, fp)
	}
}