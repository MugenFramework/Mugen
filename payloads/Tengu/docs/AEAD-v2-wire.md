# Tengu application crypto v2 (AEAD)

Teamserver support lives in `teamserver/pkg/agent/tengu_aead_v2.go`. **Implant support is not merged yet** — implement against this doc and `teamserver/pkg/agent/testdata/tengu_aead_v2_golden.json`.

## Frame layout (after HTTP/DNS/DoH header)

Unchanged outer header (12 bytes, big-endian): `Size`, `Magic` (`0x54454E47`), `AgentID`.

### Legacy stream (v1)

`[nonce:12][chacha20_xor(ciphertext)]` — counter 0, RFC 7539 ChaCha20 without Poly1305.

### AEAD v2

`[version:1=0x02][seq:8 BE][nonce:12][ciphertext||tag:16]` using **ChaCha20-Poly1305** (RFC 8439).

- **AAD** = first 9 bytes of frame (`version || seq`).
- **seq** monotonic per direction; teamserver rejects `seq <= last_recv`.
- After first inbound v2 frame, teamserver replies with v2 as well.

## Build flag (planned)

`-DTENGU_AEAD_V2=1` in the Tengu `gcc` line (see `teamserver/pkg/common/builder/tengu.go`) to switch `encrypted_c2_post` to AEAD seal/open.

## Test vector

Golden JSON from teamserver tests (`go test -tags=writegolden ./pkg/agent/ -run TestWriteTenguAEADv2GoldenFile` to regenerate):

- `key_hex`: 32-byte session key
- `seq`: 1
- `plaintext_hex`: inner body before AEAD
- `frame_hex`: bytes after the 12-byte agent header