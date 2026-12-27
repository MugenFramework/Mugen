package server

import (
	"testing"

	"Mugen/pkg/auth"
	"Mugen/pkg/common"
	"Mugen/pkg/packager"
	"Mugen/pkg/profile"
)

func profileWithMinVersion(min string) *profile.Profile {
	return &profile.Profile{
		Config: profile.MugenConfig{
			Server: &profile.ServerProfile{MinClientVersion: min},
			Operators: &profile.OperatorsBlock{
				Users: []profile.UsersBlock{
					{Name: "alice", Password: "s3cret"},
				},
			},
		},
	}
}

func loginPK(clientVersion string) packager.Package {
	hash := auth.OperatorSha3Hex("s3cret")
	return packager.Package{
		Head: packager.Head{Event: packager.Type.InitConnection.Type, User: "alice"},
		Body: packager.Body{
			SubEvent: packager.Type.InitConnection.OAuthRequest,
			Info: map[string]any{
				"User":          "alice",
				"Password":      hash,
				"ClientVersion": clientVersion,
			},
		},
	}
}

func TestClientAuthenticate_clientVersionGate(t *testing.T) {
	ts := &Teamserver{Profile: profileWithMinVersion("0.3.0")}
	if !ts.ClientAuthenticate(loginPK(common.ClientProtocolVersion)) {
		t.Fatal("expected 0.3.0 client to pass")
	}
	if ts.ClientAuthenticate(loginPK("0.2.0")) {
		t.Fatal("expected old client to fail")
	}
	if ts.ClientAuthenticate(loginPK("")) {
		t.Fatal("expected missing client version to fail when min set")
	}

	ts.Profile.Config.Server.MinClientVersion = ""
	if !ts.ClientAuthenticate(loginPK("")) {
		t.Fatal("expected missing client version ok when min unset")
	}
}