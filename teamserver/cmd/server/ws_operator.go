package server

import (
	"fmt"
	"time"

	"Mugen/pkg/colors"
	"Mugen/pkg/logger"
	"Mugen/pkg/packager"

	"github.com/gorilla/websocket"
)

// operatorWSReadWait must exceed the client keepalive interval (see Connector.cc).
const (
	operatorWSReadWait  = 3 * time.Minute
	operatorWSWriteWait = 10 * time.Second
)

func configureOperatorWebSocket(conn *websocket.Conn) {
	_ = conn.SetReadDeadline(time.Now().Add(operatorWSReadWait))

	conn.SetPingHandler(func(appData string) error {
		_ = conn.SetReadDeadline(time.Now().Add(operatorWSReadWait))
		err := conn.WriteControl(websocket.PongMessage, []byte(appData), time.Now().Add(operatorWSWriteWait))
		if err == websocket.ErrCloseSent {
			return nil
		}
		return err
	})

	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(operatorWSReadWait))
	})
}

func operatorPackageValid(pk packager.Package) bool {
	return pk.Head.Event != 0
}

// operatorDispatchImpl is swappable in tests to assert panic recovery.
var operatorDispatchImpl = func(t *Teamserver, pk packager.Package) {
	t.DispatchEvent(pk)
}

func (t *Teamserver) dispatchOperatorEvent(pk packager.Package) {
	defer func() {
		if r := recover(); r != nil {
			logger.Error(fmt.Sprintf("DispatchEvent panic: %v", r))
		}
	}()
	operatorDispatchImpl(t, pk)
}

func (t *Teamserver) closeUnauthenticatedClient(id string, client *Client, reason string) {
	logger.Warn("Operator websocket " + colors.Yellow(id) + ": " + reason)
	_ = client.Connection.Close()
	t.Clients.Delete(id)
}