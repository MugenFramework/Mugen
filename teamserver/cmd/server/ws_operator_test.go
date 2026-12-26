package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"Mugen/pkg/packager"

	"github.com/gorilla/websocket"
)

var wsUpgrader = websocket.Upgrader{}

func TestOperatorPackageValid_rejectsEmpty(t *testing.T) {
	if operatorPackageValid(packager.Package{}) {
		t.Fatal("expected empty package to be invalid")
	}
}

func TestOperatorPackageValid_acceptsEvent(t *testing.T) {
	pk := packager.Package{}
	pk.Head.Event = packager.Type.InitConnection.Type
	if !operatorPackageValid(pk) {
		t.Fatal("expected package with event to be valid")
	}
}

func TestCreatePackage_invalidJSON_notValidOperatorPackage(t *testing.T) {
	p := packager.NewPackager()
	pk := p.CreatePackage("{not-json")
	if operatorPackageValid(pk) {
		t.Fatal("invalid JSON must not produce a dispatchable operator package")
	}
}

func TestConfigureOperatorWebSocket_clientPingKeepsSession(t *testing.T) {
	readDone := make(chan error, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := wsUpgrader.Upgrade(w, r, nil)
		if err != nil {
			readDone <- err
			return
		}
		defer conn.Close()
		configureOperatorWebSocket(conn)
		_, _, err = conn.ReadMessage()
		readDone <- err
	}))
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}

	if err := conn.WriteControl(websocket.PingMessage, []byte("mugen"), time.Now().Add(time.Second)); err != nil {
		_ = conn.Close()
		t.Fatalf("client ping: %v", err)
	}
	if err := conn.WriteMessage(websocket.BinaryMessage, []byte(`{"Head":{"Event":1,"User":"t","Time":"now"},"Body":{"SubEvent":1,"Info":{}}}`)); err != nil {
		_ = conn.Close()
		t.Fatalf("payload after ping: %v", err)
	}

	select {
	case err := <-readDone:
		_ = conn.Close()
		if err != nil {
			t.Fatalf("server read after client ping: %v", err)
		}
	case <-time.After(3 * time.Second):
		_ = conn.Close()
		t.Fatal("timed out waiting for server to read operator payload")
	}
}

func TestDispatchOperatorEvent_recoversPanic(t *testing.T) {
	orig := operatorDispatchImpl
	defer func() { operatorDispatchImpl = orig }()

	operatorDispatchImpl = func(_ *Teamserver, _ packager.Package) {
		panic("test panic")
	}

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("panic must not escape dispatchOperatorEvent: %v", r)
		}
	}()

	ts := &Teamserver{}
	pk := packager.Package{}
	pk.Head.Event = packager.Type.Chat.Type
	ts.dispatchOperatorEvent(pk)
}