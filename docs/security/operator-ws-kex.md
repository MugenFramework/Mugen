# Operator WebSocket session KEX

After TLS login, client and teamserver may upgrade to **application-layer AEAD** on the operator JSON wire.

## Handshake (cleartext inside TLS)

1. Client login `Info` includes **`OperatorKEXClientPub`** (64 hex chars, X25519).
2. On success, `Info` includes **`OperatorKEXServerPub`** (ephemeral server public key).
3. Both sides derive a 32-byte key: `HKDF-SHA256(ECDH, info="mugen-operator-ws-v1")`.

Profile flag **`RequireOperatorSessionKEX`** rejects logins without a client public key.

## Wire after auth

JSON objects use **`{"Enc":"<base64>"}`** where the payload is the same AEAD v2 frame as agent C2 (`0x02`, seq, ChaCha20-Poly1305). Login success/error stay cleartext.

Implementation: `teamserver/cmd/server/operator_session.go`, `teamserver/pkg/common/crypt/operator_*.go`, client `Connector.cc` + `Util/operator_*`.