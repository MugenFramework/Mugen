package server

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"Mugen/pkg/common/crypt"
	"Mugen/pkg/packager"
)

type operatorWSEnvelope struct {
	Enc string `json:"Enc"`
}

func operatorEventCleartext(pk packager.Package) bool {
	if pk.Head.Event != packager.Type.InitConnection.Type {
		return false
	}
	switch pk.Body.SubEvent {
	case packager.Type.InitConnection.Success, packager.Type.InitConnection.Error, packager.Type.InitConnection.OAuthRequest:
		return true
	default:
		return false
	}
}

func (t *Teamserver) establishOperatorSessionKEX(client *Client, pk packager.Package) (serverPubHex string, err error) {
	if client == nil {
		return "", fmt.Errorf("nil client")
	}
	clientPubHex, _ := pk.Body.Info["OperatorKEXClientPub"].(string)
	require := t.RequireOperatorSessionKEX
	if clientPubHex == "" {
		if require {
			return "", fmt.Errorf("missing OperatorKEXClientPub")
		}
		return "", nil
	}
	clientPub, err := crypt.DecodeOperatorKEXPublicKey(clientPubHex)
	if err != nil {
		return "", err
	}
	sPriv, sPub, err := crypt.OperatorKEXGenerate()
	if err != nil {
		return "", err
	}
	sessionKey, err := crypt.OperatorSessionKey(sPriv, clientPub)
	if err != nil {
		return "", err
	}
	client.OperatorSessionKey = sessionKey
	client.OperatorWSAEADActive = true
	return hex.EncodeToString(sPub), nil
}

func (client *Client) sealOperatorWS(plaintext []byte) ([]byte, error) {
	if !client.OperatorWSAEADActive || len(client.OperatorSessionKey) != 32 {
		return plaintext, nil
	}
	client.OperatorSendSeq++
	frame, err := crypt.OperatorWSSeal(client.OperatorSessionKey, client.OperatorSendSeq, plaintext)
	if err != nil {
		return nil, err
	}
	env := operatorWSEnvelope{Enc: base64.StdEncoding.EncodeToString(frame)}
	return json.Marshal(env)
}

func (client *Client) openOperatorWS(raw []byte) ([]byte, error) {
	if !client.OperatorWSAEADActive || len(client.OperatorSessionKey) != 32 {
		return raw, nil
	}
	var env operatorWSEnvelope
	if err := json.Unmarshal(raw, &env); err != nil || env.Enc == "" {
		return raw, nil
	}
	frame, err := base64.StdEncoding.DecodeString(env.Enc)
	if err != nil {
		return nil, err
	}
	pt, seq, ok := crypt.OperatorWSOpen(client.OperatorSessionKey, frame, client.OperatorRecvSeq)
	if !ok {
		return nil, fmt.Errorf("operator ws aead open failed")
	}
	client.OperatorRecvSeq = seq
	return pt, nil
}