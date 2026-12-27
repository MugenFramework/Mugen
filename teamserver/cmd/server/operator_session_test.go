package server

import (
	"encoding/hex"
	"encoding/json"
	"testing"

	"Mugen/pkg/common/crypt"
	"Mugen/pkg/packager"
)

func TestEstablishOperatorSessionKEX(t *testing.T) {
	cPriv, cPub, err := crypt.OperatorKEXGenerate()
	if err != nil {
		t.Fatal(err)
	}
	ts := &Teamserver{}
	client := &Client{}
	pk := packager.Package{
		Body: packager.Body{
			Info: map[string]any{
				"OperatorKEXClientPub": hex.EncodeToString(cPub),
			},
		},
	}
	serverPubHex, err := ts.establishOperatorSessionKEX(client, pk)
	if err != nil || serverPubHex == "" {
		t.Fatalf("kex: %v pub=%q", err, serverPubHex)
	}
	serverPub, _ := hex.DecodeString(serverPubHex)
	cKey, _ := crypt.OperatorSessionKey(cPriv, serverPub)
	if string(cKey) != string(client.OperatorSessionKey) {
		t.Fatal("session key mismatch")
	}
	plain := []byte(`{"Head":{"Event":2}}`)
	sealed, err := client.sealOperatorWS(plain)
	if err != nil {
		t.Fatal(err)
	}
	var env operatorWSEnvelope
	if err := json.Unmarshal(sealed, &env); err != nil || env.Enc == "" {
		t.Fatal("expected Enc envelope")
	}
}