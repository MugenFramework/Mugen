package server

import (
	"testing"

	"Mugen/pkg/packager"
)

func TestDisconnectOtherOperatorSessions(t *testing.T) {
	ts := &Teamserver{}

	ts.Clients.Store("old", &Client{
		ClientID:      "old",
		Username:      "alice",
		Authenticated: true,
		Packager:      packager.NewPackager(),
	})
	ts.Clients.Store("new", &Client{
		ClientID: "new",
		Packager: packager.NewPackager(),
	})

	ts.disconnectOtherOperatorSessions("alice", "new")

	if _, ok := ts.Clients.Load("old"); ok {
		t.Fatal("stale session should be removed")
	}
	if _, ok := ts.Clients.Load("new"); !ok {
		t.Fatal("keep client should remain")
	}
}