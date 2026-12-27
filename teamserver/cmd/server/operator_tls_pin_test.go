package server

import (
	"testing"

	"Mugen/pkg/auth"
	"Mugen/pkg/common"
	"Mugen/pkg/packager"
	"Mugen/pkg/profile"
)

func TestClientAuthenticate_teamserverTLSPin(t *testing.T) {
	const pin = "11:22:33:44:55:66:77:88:99:AA:BB:CC:DD:EE:FF:00:11:22:33:44:55:66:77:88:99:AA:BB:CC:DD:EE:FF"
	ts := &Teamserver{
		Profile: &profile.Profile{
			Config: profile.MugenConfig{
				Server: &profile.ServerProfile{PinTeamserverTLS: pin},
				Operators: &profile.OperatorsBlock{
					Users: []profile.UsersBlock{{Name: "alice", Password: "s3cret"}},
				},
			},
		},
	}
	hash := auth.OperatorSha3Hex("s3cret")
	okPK := packager.Package{
		Head: packager.Head{Event: packager.Type.InitConnection.Type, User: "alice"},
		Body: packager.Body{
			SubEvent: packager.Type.InitConnection.OAuthRequest,
			Info: map[string]any{
				"User":                    "alice",
				"Password":                hash,
				"ClientVersion":           common.ClientProtocolVersion,
				"ObservedTeamserverTLS":   pin,
			},
		},
	}
	if !ts.ClientAuthenticate(okPK) {
		t.Fatal("expected success with matching pin")
	}
	badPK := okPK
	badPK.Body.Info = map[string]any{
		"User":                  "alice",
		"Password":              hash,
		"ClientVersion":         common.ClientProtocolVersion,
		"ObservedTeamserverTLS": "00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00",
	}
	if ts.ClientAuthenticate(badPK) {
		t.Fatal("expected TLS pin mismatch to fail auth")
	}
}