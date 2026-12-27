# Agent INIT wire hardening (Tengu + Demon)

Optional layers (profile + matching build flags):

| Feature | Profile (Teamserver block) | Builder config | Wire |
|--------|----------------------------|----------------|------|
| Encrypted INIT body | `TenguInitPSK` (64 hex) | `TenguInitPSK` or `DemonInitPSK` (same hex) | After 12-byte header: `0x01` + ChaCha20 stream (nonce‖ct) over full inner (incl. session/AES key material) |
| Encrypted INIT response | `EncryptTenguInitResponse` | `TenguEncryptInitResponse=true` | HTTP response `nonce‖ct` for 4-byte LE agent ID |

PSK must match on teamserver and implant build. Cleartext INIT remains supported when PSK is unset.

Code: `teamserver/pkg/agent/tengu_init_wire.go`, `payloads/Tengu/src/commands.c`, `payloads/Demon/src/crypt/DemonInitWire.c`.